package verifylive

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

// component is one declared service or component: where it is, optionally its type, and the slots it must hold.
type component struct {
	Ord   string   `json:"ord"`
	Type  string   `json:"type"`
	Slots []string `json:"slots"`
}

// spec is the optional --spec file (JSON): what the module.xml cannot say.
//
//	components      [{ord: "/Services/MyService", type?: "MyModule:MyService", slots?: ["enabled"]}]
//	log_categories  [logger names]; a logger is the category or starts with "<category>."; default: the module name
type spec struct {
	Components    []component `json:"components"`
	LogCategories []string    `json:"log_categories"`
}

var (
	slotPath = regexp.MustCompile(`^(/[A-Za-z0-9_$.\-]+)+$`)
	slotName = regexp.MustCompile(`^[A-Za-z0-9_$]+$`)
	typeSpec = regexp.MustCompile(`^[A-Za-z0-9_]+:[A-Za-z0-9_]+$`)
	category = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)
)

// loadSpec reads and validates the spec file; "" is the empty spec.
func loadSpec(path string) (*spec, error) {
	sp := &spec{}
	if path == "" {
		return sp, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("spec %s: %v", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(sp); err != nil {
		return nil, fmt.Errorf("spec %s: %v", path, err)
	}
	for _, c := range sp.Components {
		if !slotPath.MatchString(c.Ord) || bytes.Contains([]byte(c.Ord), []byte("..")) {
			return nil, fmt.Errorf("spec %s: ord %q is not a slot path such as /Services/MyService", path, c.Ord)
		}
		if c.Type != "" && !typeSpec.MatchString(c.Type) {
			return nil, fmt.Errorf("spec %s: type %q of %s is not module:Type", path, c.Type, c.Ord)
		}
		for _, s := range c.Slots {
			if !slotName.MatchString(s) {
				return nil, fmt.Errorf("spec %s: slot name %q of %s has characters a slot name has not", path, s, c.Ord)
			}
		}
	}
	for _, c := range sp.LogCategories {
		if !category.MatchString(c) {
			return nil, fmt.Errorf("spec %s: log category %q has characters a logger name has not", path, c)
		}
	}
	return sp, nil
}
