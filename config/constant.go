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

// Package config is a holder of commonly used multiple times
package config

const (
	// ChartsDir is the directory inside a package that holds the Helm chart tarballs
	// `.spec.config.charts` declares, one per entry, under the entry's index. Nothing
	// uploads these: a chart reaches the cluster inside the HelmChart resource cargoship
	// writes, so the bytes are read here on the management node and never land on a host.
	ChartsDir = "charts"
	// FilesDir string key
	FilesDir = "files"
	// ImagesDir string key
	ImagesDir = "images"
	// MultiArch is the architecture name a package uses when it targets more than one architecture.
	MultiArch = "multi"
	// OSDir string key
	OSDir = "os"
	// SELinuxDir is the directory inside a package that holds the sourced SELinux policy modules, one per entry, under the entry's index.
	SELinuxDir = "selinux"
	// SelectorAPT string key
	SelectorAPT = "apt"
	// SelectorBIN string key
	SelectorBIN = "binary"
	// SelectorRPM string key
	SelectorRPM = "rpm"
	// TarBallDir string key
	TarBallDir = "tar"
	// ValuesDir is the directory inside a package that holds its values files and their schema.
	ValuesDir = "values"
	// ValuesSchema is the name the values schema is stored under inside ValuesDir.
	ValuesSchema = "values.schema.json"
)

const (
	// EngineAudit string key
	EngineAudit = "audit"
	// EngineConfig string key
	EngineConfig = "config"
	// EngineManifest string key
	EngineManifest = "manifest"
	// EnginePSS string key
	EnginePSS = "podSecurity"
)

const (
	// OutputFormatJSON json output format
	OutputFormatJSON = "json"
	// OutputFormatYAML yaml output format
	OutputFormatYAML = "yaml"
)

const (
	// TimeFormat is the time.Time layout used for timestamps embedded in generated log file names.
	TimeFormat = "2006.01.02-15.04.05.00"
)
