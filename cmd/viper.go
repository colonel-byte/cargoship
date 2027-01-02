// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/config/lang"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types"
	goyaml "github.com/goccy/go-yaml"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

var (
	v            *viper.Viper
	vConfigError error

	// resolvedConfig holds config values resolved through viper's normal
	// defaults > env > config-file precedence pipeline (NOT flags -- flags are
	// never bound back into viper). It is distinct from distroCfg in root.go,
	// which is populated by a separate, stricter, non-viper YAML parse that
	// doesn't see defaults or env vars. Populated once, inside initViper(),
	// which itself only runs once per process (guarded by `if v != nil`).
	resolvedConfig types.DistroConfig
)

// configFileName is the base name looked for, without its extension.
const configFileName = "cargoship-config"

// configFileExt is the documented extension, and the one every other mention in the tree uses: the
// sample at the repository root, the generated schema, the README, and the Ansible collection's
// role documentation all name cargoship-config.yaml.
const configFileExt = ".yaml"

// configFileExts is every extension read, in precedence order. Both spell YAML, which is the only
// format cargoship supports for this file.
//
// Discovery is done here rather than left to viper, whose searchInPath walks all twelve extensions
// it supports with json ahead of yaml -- so a stray cargoship-config.json in the working directory
// took precedence over the file all of those documents name, with nothing in the output to say
// which one had been read. ".yml" stays readable because viper accepted it before this change and
// it is the same format; dropping it would have quietly stopped reading a file that works today.
func configFileExts() []string {
	return []string{configFileExt, ".yml"}
}

// configSearchPaths is where the config file is looked for when CARGOSHIP_CONFIG does not name one
// outright, in the order searched.
//
// It is a function rather than two lines inside initViper so that PrintViperConfigUsed can report
// the same list it searched. The two had no reason to agree before, and an operator whose config
// was not being picked up had nothing to read.
//
// $HOME/.zarf is inherited from the zarf ancestry rather than chosen, and is kept because moving it
// would silently stop reading a file that operators already have.
func configSearchPaths() []string {
	return []string{".", "$HOME/.zarf"}
}

// findConfigFile returns the first readable configFileName+configFileExt across the search paths,
// or "" when there is none.
func findConfigFile(paths []string) string {
	for _, dir := range paths {
		for _, ext := range configFileExts() {
			candidate := filepath.Join(os.ExpandEnv(dir), configFileName+ext)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate
			}
		}
	}
	return ""
}

// unreadableConfigFile returns a file in the search paths named configFileName carrying an
// extension cargoship does not read, or "" when there is none.
//
// It exists so that a run can name the file the operator probably meant. viper used to read a
// cargoship-config.json or .toml sitting there; now it does not, and being told only that no
// config file was found would leave nothing to work from.
func unreadableConfigFile(paths []string) string {
	readable := configFileExts()

	for _, dir := range paths {
		expanded := os.ExpandEnv(dir)
		entries, err := os.ReadDir(expanded)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasPrefix(name, configFileName+".") {
				continue
			}
			if slices.Contains(readable, filepath.Ext(name)) {
				continue
			}
			return filepath.Join(expanded, name)
		}
	}
	return ""
}

func initViper() error {
	// Already initialized by some other command
	if v != nil {
		return nil
	}

	v = viper.New()
	cfgFile := os.Getenv("CARGOSHIP_CONFIG")

	// Don't forget to read config either from cfgFile or from home directory!
	if cfgFile != "" {
		// Use config file from the flag.
		v.SetConfigFile(cfgFile)
	} else if found := findConfigFile(configSearchPaths()); found != "" {
		// Named outright rather than handed to viper's own search, for the reason on
		// configFileExt. When nothing is found, viper is left with no config file at all and
		// ReadInConfig returns the not-found error the caller below already tolerates.
		v.SetConfigFile(found)
	}

	v.SetEnvPrefix("distro")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Must run before ReadInConfig/Unmarshal below: v.Unmarshal only discovers a key
	// that's already "known" to viper (via SetDefault, a config-file entry, or an
	// explicit Set) -- see the comment on setDefaults for why this matters for
	// env-var-only values. Calling this after Unmarshal would silently break env-var
	// support for every key not also present in the user's config file.
	setDefaults()

	// This logger exists to report a config file that was found and could not be used, which
	// happens before any flag is parsed and so before the real logger exists. It writes to
	// stderr because it is a log: commands that emit a document -- schema, validate,
	// inventory from-ansible -- put that document on stdout, and a warning mixed into it
	// corrupts whatever the output was piped into.
	log, err := logger.New(logger.Config{
		Level:       logger.Info,
		Format:      logger.FormatConsole,
		Destination: os.Stderr,
		Color:       true,
	})
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	vConfigError = v.ReadInConfig()
	if vConfigError != nil {
		// A missing config file is expected when running on flags/env/defaults alone; ignore it.
		// Any other error (e.g. malformed YAML, permission denied) means a config file was found
		// but couldn't be used, so surface it instead of silently falling back to defaults.
		if notFoundErr, ok := errors.AsType[viper.ConfigFileNotFoundError](vConfigError); !ok {
			log.Warn(lang.CmdViperErrLoadingConfigFile, "error", vConfigError)
		} else {
			log.Debug(lang.CmdViperErrLoadingConfigFile, "error", notFoundErr)
		}
	}

	// Populated regardless of vConfigError above: defaults/env vars still need to
	// resolve even when no config file was found. Never fatal -- a bad unmarshal
	// just means flags fall back to their Go zero values as the viper-seed default.
	if err := v.Unmarshal(&resolvedConfig); err != nil {
		log.Warn(lang.CmdViperErrLoadingConfigFile, "error", err)
	}

	// Must run after the Unmarshal above and before any flag is seeded from resolvedConfig.
	// Never fatal, same reasoning as the Unmarshal: a home directory that cannot be resolved
	// leaves the paths as written, which fails later naming the path the operator gave.
	if err := expandHomePaths(&resolvedConfig); err != nil {
		log.Warn(lang.CmdViperErrLoadingConfigFile, "error", err)
	}

	// RegistryOverride and FileOverride are mapstructure:"-" (see types.DistroConfig) and must
	// be read directly from the config file, bypassing viper's Unmarshal above: their map keys
	// are registry domains like "docker.io" and URL prefixes like "https://rpm.rancher.io", and
	// viper always treats "." as a nested-key delimiter when merging its settings tree, silently
	// corrupting any such key into a nested map. Never fatal, same reasoning as the Unmarshal
	// above.
	if cfgPath := v.ConfigFileUsed(); cfgPath != "" {
		createOpts, err := loadCreateOverrides(cfgPath)
		if err != nil {
			log.Warn(lang.CmdViperErrLoadingConfigFile, "error", err)
		} else {
			resolvedConfig.DistroOpts.CreateOpts.RegistryOverride = createOpts.RegistryOverride
			resolvedConfig.DistroOpts.CreateOpts.FileOverride = createOpts.FileOverride
		}
	}

	return nil
}

// expandHomePaths rewrites a leading ~ in every path-valued field of cfg into the running user's
// home directory.
//
// A shell expands ~ before cargoship ever sees a flag value, which is why
// `--age-identity-file ~/.age/cargoship.key` works. Nothing expands it in a config file or an
// environment variable, so without this the literal "~/.age/cargoship.key" reaches os.Open and
// fails -- a config file that names a path a shell would have found.
//
// Every field listed here is one cargoship opens itself. AgeOpts.Recipients is deliberately absent:
// it holds public keys, not paths. SigningKey is present even though it may name a Cosign key
// provider rather than a file (env://) -- that does not begin with ~, so it passes through untouched.
//
// The `parsePath` calls that seed the tmpdir and cache flags in flag.go cover two of these fields
// already; they are left in place and are a no-op once this has run.
func expandHomePaths(cfg *types.DistroConfig) error {
	paths := []*string{
		&cfg.CachePath,
		&cfg.TempDirectory,
		&cfg.DistroOpts.KubeConfig,
		&cfg.DistroOpts.ReceiptPath,
		&cfg.DistroOpts.Output,
		&cfg.DistroOpts.PublicKey,
		&cfg.DistroOpts.PublishOpts.SigningKey,
		// The deprecated key is still honoured when content_store is unset, so a leading ~ in
		// it still has to be expanded.
		&cfg.DistroOpts.CreateOpts.HaulerStore, //nolint:staticcheck // SA1019: deprecated on purpose
	}
	for i := range cfg.DistroOpts.CreateOpts.ContentStore {
		paths = append(paths, &cfg.DistroOpts.CreateOpts.ContentStore[i])
	}
	for i := range cfg.AgeOpts.IdentityFiles {
		paths = append(paths, &cfg.AgeOpts.IdentityFiles[i])
	}
	for i := range cfg.AgeOpts.RecipientsFiles {
		paths = append(paths, &cfg.AgeOpts.RecipientsFiles[i])
	}

	for _, path := range paths {
		expanded, err := config.GetAbsHomePath(*path)
		if err != nil {
			return err
		}
		*path = expanded
	}
	return nil
}

// loadCreateOverrides reads the whole `.distro.create` section directly out of the config file
// at cfgPath. It exists because every override map in that section is mapstructure:"-" -- see
// the comment where it's called in initViper for why viper's Unmarshal can't be trusted with
// them. One read covers all of them, so adding another override map needs no second pass.
func loadCreateOverrides(cfgPath string) (types.DistroCreateOptions, error) {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return types.DistroCreateOptions{}, err
	}
	var fileConfig types.DistroConfig
	if err := goyaml.UnmarshalWithOptions(raw, &fileConfig); err != nil {
		return types.DistroCreateOptions{}, err
	}
	return fileConfig.DistroOpts.CreateOpts, nil
}

// configPath derives a viper dot-path key for a field in types.DistroConfig by
// reading the same struct tags v.Unmarshal(&resolvedConfig) decodes against, so the
// key can never silently drift from what actually gets populated. fieldNames is the
// chain of Go struct field names from DistroConfig down to the target field, e.g.
// configPath("DistroOpts", "OCIConcurrency") -> "distro.oci_concurrency".
//
// A field excluded from Unmarshal (mapstructure:"-", see config.go) falls back to its
// json tag, which still names the same viper key -- those fields are read directly via
// raw v.Get/v.IsSet calls elsewhere, but the key itself still comes from one place.
//
// Panics on a bad field chain: this only ever runs against the fixed types.DistroConfig
// shape during startup, so a mismatch is a programming error that should fail loud
// immediately, not silently resolve to an empty/wrong key.
func configPath(fieldNames ...string) string {
	t := reflect.TypeFor[types.DistroConfig]()
	parts := make([]string, 0, len(fieldNames))
	for _, name := range fieldNames {
		field, ok := t.FieldByName(name)
		if !ok {
			panic(fmt.Sprintf("configPath: no field %q in %s", name, t))
		}
		key := field.Tag.Get("mapstructure")
		if key == "" || key == "-" {
			key, _, _ = strings.Cut(field.Tag.Get("json"), ",")
		}
		if key == "" || key == "-" {
			panic(fmt.Sprintf("configPath: field %q has no usable mapstructure or json tag", name))
		}
		parts = append(parts, key)
		t = field.Type
	}
	return strings.Join(parts, ".")
}

func setDefaults() {
	v.SetDefault(configPath("LogLevel"), loggingLevelDefault)
	v.SetDefault(configPath("CachePath"), config.DefaultCachePath)
	v.SetDefault(configPath("LogFormat"), string(logger.FormatConsole))
	v.SetDefault(configPath("TempDirectory"), "/tmp")
	v.SetDefault(configPath("Timeout"), "60m")
	v.SetDefault(configPath("NoColor"), false)
	v.SetDefault(configPath("LogFile"), false)

	v.SetDefault(configPath("DistroOpts", "OCIConcurrency"), 6)
	v.SetDefault(configPath("DistroOpts", "Concurrency"), 30)
	v.SetDefault(configPath("DistroOpts", "HostUpdate"), false)
	v.SetDefault(configPath("DistroOpts", "FirewallUpdate"), false)
	v.SetDefault(configPath("DistroOpts", "LabelNodes"), false)
	v.SetDefault(configPath("DistroOpts", "AllowUnmanagedNodes"), false)
	v.SetDefault(configPath("DistroOpts", "AllowDowngrade"), false)
	v.SetDefault(configPath("DistroOpts", "StrictValues"), false)
	v.SetDefault(configPath("DistroOpts", "UpdateKubeConfig"), true)
	v.SetDefault(configPath("DistroOpts", "SetCurrentContext"), true)
	v.SetDefault(configPath("DistroOpts", "NodeReady", "Interval"), phase.DefaultNodeReadyInterval.String())
	v.SetDefault(configPath("DistroOpts", "NodeReady", "Passes"), phase.DefaultNodeReadyPasses)

	// The keys below have no real default value beyond the Go zero value -- they're
	// registered anyway (not skipped) because v.Unmarshal(&resolvedConfig) only picks
	// up a key that's "known" to viper (via SetDefault, a config-file entry, or an
	// explicit Set). A key set *only* through an environment variable is invisible to
	// Unmarshal without this: AutomaticEnv resolves it fine for a direct v.GetString
	// call, but Unmarshal builds its result from v.AllKeys(), which never learns about
	// an env-only key on its own. Confirmed via a standalone reproduction before adding
	// these -- omitting any of them silently drops that key's env-var support.
	v.SetDefault(configPath("Architecture"), "")
	v.SetDefault(configPath("DistroOpts", "WorkerConcurrency"), "0")
	v.SetDefault(configPath("DistroOpts", "UploadLimit"), "")
	v.SetDefault(configPath("DistroOpts", "KubeConfig"), "")
	v.SetDefault(configPath("DistroOpts", "CreateOpts", "ContentStore"), []string{})
	v.SetDefault(configPath("DistroOpts", "CreateOpts", "HaulerStore"), "")
	v.SetDefault(configPath("DistroOpts", "CreateOpts", "Zarf"), false)
	v.SetDefault(configPath("DistroOpts", "ReceiptPath"), "")
	v.SetDefault(configPath("DistroOpts", "Type"), "")
	v.SetDefault(configPath("DistroOpts", "Retry"), 0)
	v.SetDefault(configPath("DistroOpts", "PublishOpts", "SigningKey"), "")
	v.SetDefault(configPath("DistroOpts", "PublishOpts", "SigningKeyPassword"), "")
	v.SetDefault(configPath("DistroOpts", "PublishOpts", "ArchTags"), true)
	v.SetDefault(configPath("DistroOpts", "PublicKey"), "")

	// Registered for the same reason as the keys above: without a default, Unmarshal never learns
	// the key exists and the `.age` section resolves to nothing when it is set only in the
	// environment. Empty slices rather than nil so that a command reading them before any config
	// file has been found gets the same shape either way.
	v.SetDefault(configPath("AgeOpts", "IdentityFiles"), []string{})
	v.SetDefault(configPath("AgeOpts", "Recipients"), []string{})
	v.SetDefault(configPath("AgeOpts", "RecipientsFiles"), []string{})
}

type outputFormat string

const (
	outputJSON outputFormat = "json"
	outputYAML outputFormat = "yaml"
)

// must implement this interface for cmd.Flags().VarP
var _ pflag.Value = (*outputFormat)(nil)

func (o *outputFormat) Set(s string) error {
	switch s {
	case string(outputJSON), string(outputYAML):
		*o = outputFormat(s)
		return nil
	default:
		return fmt.Errorf("invalid output format: %s", s)
	}
}

func (o *outputFormat) String() string {
	return string(*o)
}

func (o *outputFormat) Type() string {
	return "outputFormat"
}
