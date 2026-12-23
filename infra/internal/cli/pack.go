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

package cli

import (
	"fmt"

	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/bundle"
	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/manifest"
	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/source"
	"github.com/spf13/cobra"
)

func newPackCommand() *cobra.Command {
	var manifestPath string
	var chartsDir string
	var chartRepo string
	var version string
	var outputDir string

	cmd := &cobra.Command{
		Use:   "pack",
		Short: "Assemble a verified, self-contained stack tgz",
		RunE: func(cmd *cobra.Command, _ []string) error {
			m, err := manifest.Load(manifestPath)
			if err != nil {
				return err
			}
			var chartSource source.ChartSource
			if chartRepo != "" {
				chartSource = source.NewHTTPSource(chartRepo, nil)
			} else {
				chartSource = source.NewLocalSource(chartsDir)
			}
			assembler := bundle.Assembler{Source: chartSource}
			result, err := assembler.Assemble(cmd.Context(), m, bundle.Options{Version: version, OutputDir: outputDir})
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "bundle written to %s\n", result.Path)
			return err
		},
	}
	cmd.Flags().StringVar(&manifestPath, "manifest", "stack-manifest.yaml", "path to stack-manifest.yaml")
	cmd.Flags().StringVar(&chartsDir, "charts-dir", "./charts", "directory containing local chart tgz files")
	cmd.Flags().StringVar(&chartRepo, "chart-repo", "", "HTTP(S) chart repository base URL (overrides --charts-dir)")
	cmd.Flags().StringVar(&version, "version", "", "stack bundle version, for example v0.1.0")
	cmd.Flags().StringVar(&outputDir, "output", "dist/", "directory for the generated bundle")
	_ = cmd.MarkFlagRequired("version")
	return cmd
}
