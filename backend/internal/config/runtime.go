package config

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/trick77/ship/kit/logging"
)

// Runtime holds the live config and team keys and hot-reloads both. Readers
// get an immutable snapshot through an atomic pointer and never block on a
// reload.
type Runtime struct {
	configPath, keysPath string
	log                  *slog.Logger

	cfg  atomic.Pointer[Config]
	keys atomic.Pointer[Keys]

	mu              sync.Mutex        // serialises Reload, guards the fields below
	cfgSum, keysSum [sha256.Size]byte // the versions that are live
	// seenCfg and seenKeys are the file states the last Reload acted on (a
	// content hash, or the read error). While both are unchanged a tick does
	// nothing, so a bad file is parsed and logged once, not every
	// 30 seconds.
	seenCfg, seenKeys string
	// crossCfg and crossKeys: the cross-validation failure of the file as it
	// is now was reported, so a config waiting for keys the kubelet has not
	// mounted yet is reported once, whatever keys arrive meanwhile.
	crossCfg, crossKeys bool
}

// Load reads and cross-validates both files. Any fault is fatal: a
// collector that starts without its teams would reject every sender.
func Load(configPath, keysPath string, log *slog.Logger) (*Runtime, error) {
	r := &Runtime{configPath: configPath, keysPath: keysPath, log: log}
	cfgData, err := os.ReadFile(configPath) //nolint:gosec // operator-controlled path
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg, err := Parse(cfgData)
	if err != nil {
		return nil, fmt.Errorf("config %s: %w", configPath, err)
	}
	keysData, err := os.ReadFile(keysPath) //nolint:gosec // operator-controlled path
	if err != nil {
		return nil, fmt.Errorf("read team keys: %w", err)
	}
	keys, err := ParseKeys(keysData)
	if err != nil {
		return nil, fmt.Errorf("team keys %s: %w", keysPath, err)
	}
	extra, err := CrossValidate(cfg, keys)
	if err != nil {
		return nil, err
	}
	if len(extra) > 0 {
		log.Warn("team_keys_extra_entries", "extra", extra)
	}
	warnShortNames(log, cfg)
	r.cfg.Store(cfg)
	r.keys.Store(keys)
	r.cfgSum = sha256.Sum256(cfgData)
	r.keysSum = sha256.Sum256(keysData)
	r.seenCfg, r.seenKeys = fileState(cfgData, nil), fileState(keysData, nil)
	return r, nil
}

// Config is the current config snapshot.
func (r *Runtime) Config() *Config { return r.cfg.Load() }

// Keys is the current team-keys snapshot.
func (r *Runtime) Keys() *Keys { return r.keys.Load() }

// Run reloads every interval until ctx is done. Polling on a timer rather
// than per request means every route sees a change, whichever route
// happens to be called, and no request pays for the file reads.
func (r *Runtime) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.Reload()
		}
	}
}

// Reload re-reads both files and applies whichever changed. Change detection
// is by content hash, so a same-second rewrite is not missed and a
// Kubernetes symlink swap that leaves the content alone is a no-op. A file
// that fails to read, parse or cross-validate against the other keeps the
// previous version live. Both changed and not fitting each other, the one that
// fits the other's live version still applies: a key rotation must not wait
// for an unrelated config change whose keys are not mounted yet. Each failure
// is logged once: the next ticks see the same file state and do nothing until
// a file changes.
func (r *Runtime) Reload() {
	r.mu.Lock()
	defer r.mu.Unlock()

	cfgData, cfgErr := os.ReadFile(r.configPath)
	keysData, keysErr := os.ReadFile(r.keysPath)
	cfgState, keysState := fileState(cfgData, cfgErr), fileState(keysData, keysErr)
	if cfgState == r.seenCfg && keysState == r.seenKeys {
		return
	}
	cfgNew, keysNew := cfgState != r.seenCfg, keysState != r.seenKeys
	r.seenCfg, r.seenKeys = cfgState, keysState
	r.crossCfg = r.crossCfg && !cfgNew
	r.crossKeys = r.crossKeys && !keysNew

	cfg, keys := r.cfg.Load(), r.keys.Load()
	cfgSum, keysSum := r.cfgSum, r.keysSum
	cfgChanged, keysChanged := false, false
	switch {
	case cfgErr != nil:
		if cfgNew {
			r.fail("config_stat_failed", r.configPath, cfgErr)
		}
	case sha256.Sum256(cfgData) != r.cfgSum:
		if parsed, err := Parse(cfgData); err != nil {
			if cfgNew {
				r.fail("config_reload_failed", r.configPath, err)
			}
		} else {
			cfg, cfgSum, cfgChanged = parsed, sha256.Sum256(cfgData), true
		}
	}
	switch {
	case keysErr != nil:
		if keysNew {
			r.fail("team_keys_stat_failed", r.keysPath, keysErr)
		}
	case sha256.Sum256(keysData) != r.keysSum:
		if parsed, err := ParseKeys(keysData); err != nil {
			if keysNew {
				r.fail("team_keys_reload_failed", r.keysPath, err)
			}
		} else {
			keys, keysSum, keysChanged = parsed, sha256.Sum256(keysData), true
		}
	}
	if !cfgChanged && !keysChanged {
		return
	}

	rejectConfig := func(err error) {
		if !r.crossCfg {
			r.crossCfg = true
			r.fail("config_reload_failed", r.configPath, err)
		}
		cfgChanged = false
	}
	rejectKeys := func(err error) {
		if !r.crossKeys {
			r.crossKeys = true
			r.fail("team_keys_reload_failed", r.keysPath, err)
		}
		keysChanged = false
	}
	extra, err := CrossValidate(cfg, keys)
	if err != nil && cfgChanged && keysChanged {
		if x, liveErr := CrossValidate(r.cfg.Load(), keys); liveErr == nil {
			rejectConfig(err)
			extra, err = x, nil
		} else if x, liveErr := CrossValidate(cfg, r.keys.Load()); liveErr == nil {
			rejectKeys(err)
			extra, err = x, nil
		}
	}
	if err != nil {
		if cfgChanged {
			rejectConfig(err)
		}
		if keysChanged {
			rejectKeys(err)
		}
		return
	}
	if cfgChanged {
		r.cfg.Store(cfg)
		r.cfgSum = cfgSum
		r.log.Info("config_reloaded", "teams", len(cfg.Teams))
		warnShortNames(r.log, cfg)
	}
	if keysChanged {
		r.keys.Store(keys)
		r.keysSum = keysSum
		r.log.Info("team_keys_reloaded", "teams", len(keys.TeamNames()))
	}
	if len(extra) > 0 {
		r.log.Warn("team_keys_extra_entries", "extra", extra)
	}
}

// warnShortNames logs the automation sources whose name is too short to
// tell a bot by (Config.ShortSourceNames): the config stays live.
func warnShortNames(log *slog.Logger, cfg *Config) {
	if short := cfg.ShortSourceNames(); len(short) > 0 {
		log.Warn("automation_source_name_short", "sources", short, "min_letters", MinSourceNameLetters)
	}
}

// fileState is what a read returned: the content hash, or the error.
func fileState(data []byte, err error) string {
	if err != nil {
		return "error: " + err.Error()
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// fail logs a rejected file.
func (r *Runtime) fail(msg, path string, err error) {
	r.log.Error(msg, "path", path, logging.Err(err))
}
