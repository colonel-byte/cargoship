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

package phase

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// TestWarnUnknownCargoshipValues holds the default: a key this binary does not know is named in a
// warning, by its full path, and a package it knows all of is installed without a word.
func TestWarnUnknownCargoshipValues(t *testing.T) {
	var buf bytes.Buffer
	ctx := logger.WithContext(context.Background(),
		slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

	warnUnknownCargoshipValues(ctx, map[string]any{
		"cargoship": map[string]any{
			"etcd": map[string]any{"snapshot": map[string]any{"enabled": true}},
		},
	})
	require.Empty(t, buf.String())

	warnUnknownCargoshipValues(ctx, map[string]any{
		"cargoship": map[string]any{
			"foo": map[string]any{"bar": true},
		},
	})
	require.Contains(t, buf.String(), "level=WARN")
	require.Contains(t, buf.String(), ".cargoship.foo is not recognised by this version of cargoship")
}
