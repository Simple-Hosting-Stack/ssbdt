// Package deployeditor implements a terminal UI for creating and editing
// deployment files.
package deployeditor

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// document is a deployment file opened for editing.
type document struct {
	path     string
	cfg      *deployconfig.DeployConfig
	baseline []byte   // encoding of cfg as last loaded or saved
	isNew    bool     // the file does not exist yet
	warnings []string // things that saving would change or lose
}

// openDocument loads path, or starts an empty document if it does not exist.
func openDocument(path string) (*document, error) {
	doc := &document{path: path, cfg: &deployconfig.DeployConfig{}}

	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		doc.isNew = true
	case err != nil:
		return nil, err
	default:
		if doc.cfg, err = deployconfig.LoadDeployConfig(path); err != nil {
			if decodeErr, ok := errors.AsType[*toml.DecodeError](err); ok {
				return nil, fmt.Errorf("%s is not a valid deployment file:\n%s", path, decodeErr.String())
			}
			return nil, fmt.Errorf("%s is not a valid deployment file: %w", path, err)
		}
		doc.warnings = lossWarnings(data)
	}

	if doc.baseline, err = toml.Marshal(doc.cfg); err != nil {
		return nil, err
	}
	return doc, nil
}

func (d *document) dirty() bool {
	current, err := toml.Marshal(d.cfg)
	return err != nil || !bytes.Equal(current, d.baseline)
}

func (d *document) save() error {
	if err := os.MkdirAll(filepath.Dir(d.path), 0o755); err != nil {
		return err
	}
	if err := d.cfg.SaveDeployConfig(d.path); err != nil {
		return err
	}
	current, err := toml.Marshal(d.cfg)
	if err != nil {
		return err
	}
	d.baseline, d.isNew, d.warnings = current, false, nil
	return nil
}

// lossWarnings lists the content of a file that rewriting it would not keep.
func lossWarnings(data []byte) []string {
	var warnings []string

	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var strict *toml.StrictMissingError
	if err := decoder.Decode(&deployconfig.DeployConfig{}); errors.As(err, &strict) {
		for _, missing := range strict.Errors {
			warnings = append(warnings, "unknown setting will be removed: "+strings.Join(missing.Key(), "."))
		}
	}

	parser := unstable.Parser{KeepComments: true}
	parser.Reset(data)
	for parser.NextExpression() {
		if hasComment(parser.Expression()) {
			warnings = append(warnings, "comments will be removed")
			break
		}
	}

	return warnings
}

// hasComment searches a node, its siblings and their children. Trailing
// comments are siblings of the expression they follow.
func hasComment(node *unstable.Node) bool {
	for ; node != nil && node.Valid(); node = node.Next() {
		if node.Kind == unstable.Comment || hasComment(node.Child()) {
			return true
		}
	}
	return false
}
