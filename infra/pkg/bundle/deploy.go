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

package bundle

import (
	"fmt"
	"strings"
)

func renderDeployScript(components []StackComponent) string {
	var b strings.Builder
	b.WriteString(`#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
HELM_BIN="${HELM_BIN:-helm}"
VALUES_FILE="${VALUES_FILE:-${ROOT_DIR}/values/values.yaml}"

run_tier() {
  local tier="$1"
  shift
  local pids=()
  local spec name chart namespace pid status

  echo "==> deploying tier ${tier}"
  for spec in "$@"; do
    IFS='|' read -r name chart namespace <<< "${spec}"
    (
      "${HELM_BIN}" upgrade --install "${name}" "${ROOT_DIR}/${chart}" \
        --namespace "${namespace}" \
        --create-namespace \
        --values "${VALUES_FILE}" \
        --wait
    ) &
    pids+=("$!")
  done

  status=0
  for pid in "${pids[@]}"; do
    if ! wait "${pid}"; then
      status=1
    fi
  done
  if [[ "${status}" -ne 0 ]]; then
    echo "tier ${tier} failed" >&2
    return "${status}"
  fi
}

`)
	lastTier := 0
	for i, component := range components {
		if component.Tier != lastTier {
			if lastTier != 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, "run_tier %d", component.Tier)
			lastTier = component.Tier
		}
		fmt.Fprintf(&b, " \\\n  \"%s|%s|%s\"", component.Name, component.Chart, component.Namespace)
		if i == len(components)-1 || components[i+1].Tier != component.Tier {
			b.WriteString("\n")
		}
	}
	b.WriteString("\necho \"sail-infra-stack deployment completed\"\n")
	return b.String()
}
