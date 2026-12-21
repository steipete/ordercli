package cli

import (
	"errors"
	"os"

	"github.com/steipete/ordercli/internal/config"
)

type state struct {
	configPath string
	cfg        config.Config
	dirty      bool
}

func (s *state) foodora() *config.FoodoraConfig { return s.cfg.Foodora() }

func (s *state) deliveroo() *config.DeliverooConfig { return s.cfg.Deliveroo() }

func (s *state) glovo() *config.GlovoConfig { return s.cfg.Glovo() }

func (s *state) load() error {
	source := s.configPath
	if source == "" {
		current, legacy, err := config.Paths()
		if err != nil {
			return err
		}
		s.configPath = current
		source = current
		if _, err := os.Stat(current); errors.Is(err, os.ErrNotExist) {
			for _, path := range legacy {
				if _, err := os.Stat(path); err == nil {
					source = path
					break
				}
			}
		}
	}
	cfg, err := config.Load(source)
	if err != nil {
		return err
	}
	s.cfg = cfg
	if source != s.configPath {
		s.markDirty()
	}
	return nil
}

func (s *state) save() error {
	if !s.dirty {
		return nil
	}
	if s.configPath == "" {
		return errors.New("internal: configPath unset")
	}
	if err := config.Save(s.configPath, s.cfg); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

func (s *state) markDirty() { s.dirty = true }
