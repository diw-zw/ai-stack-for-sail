// Copyright 2026 The flytiger-eco Authors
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

// Package source provides chart artifact sources for the bundle assembler.
package source

import (
	"context"
	"io"

	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/manifest"
)

// ChartSource fetches the chart identified by component. Callers own the
// returned reader and must close it.
type ChartSource interface {
	Fetch(ctx context.Context, component manifest.Component) (io.ReadCloser, error)
}
