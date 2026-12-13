package readtools

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// addHealthSections adds the capacity section's numbers, and the platform's and the engine's
// when asked for, to s.
func (t *Tools) addHealthSections(s *healthSnap, system, service *pyjson.Object, platform, engine bool, timeout int) error {
	capacity, err := t.healthCapacity(timeout, nil)
	if err != nil {
		return err
	}
	if capacity.section == nil {
		s.notRead = append(s.notRead, obj("section", "capacity", "why", capacity.note))
	} else {
		resources, _ := capacity.section.Get("resources")
		s.values.addNumbers("capacity", resources)
	}
	if platform {
		license, err := t.healthLicense(timeout, system)
		if err != nil {
			return err
		}
		section, err := t.healthPlatform(platformArgs{timeout: timeout, warnDays: platformWarnDays, service: service}, system, license)
		if err != nil {
			return err
		}
		s.values.addNumbers("platform", section)
	}
	if engine {
		section, note, err := t.healthEngine(engineTopDef, timeout)
		if err != nil {
			return err
		}
		if section == nil {
			s.notRead = append(s.notRead, obj("section", "engine", "why", note))
		} else {
			s.values.addNumbers("engine", section)
		}
	}
	return nil
}
