/**
 * Copyright 2026 colonel-byte
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

export type Run = {
  title: string
  step: string
  elapsed: string
  passed: number
  skipped: number
  failed: string[]
  last: string
  ended: boolean
  ok: boolean
}

export type View = { runs: Run[]; tick: number; note: string }

declare module 'claude-code' {
  interface PluginState {
    'e2e-watch': { view: Shaped<View> }
  }
}
