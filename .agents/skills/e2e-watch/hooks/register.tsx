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

import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register } from 'claude-code'

import type { Run, View } from '../types'

// Run in the session's own checkout. It shows the runs of every worktree.
const WATCH = ['go', 'run', './magefiles/e2ewatch', '-view=json']
const PANE = { id: 'e2e-watch', title: 'Cluster e2e runs' }
const FRAMES = ['⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏']

const view = atom(
  { plugin: 'e2e-watch', key: 'view' } as const,
  { runs: [], tick: 0, note: 'Starting the watcher...' } as View,
  { shape: 'view-1' },
)

let isFollowing = false
let isOpen = false

async function follow($: EngineInterface): Promise<void> {
  if (isFollowing) return
  isFollowing = true
  let note = ''
  try {
    let rest = ''
    let shown = ''
    for await (const { stream, text } of $.process.spawn({ argv: WATCH })) {
      // Leaving the loop ends the watcher.
      if (!isOpen) break
      if (stream === 'stderr') {
        note = (note + text).slice(-500)
        continue
      }
      const lines = (rest + text).split('\n')
      rest = lines.pop() ?? ''
      const line = lines.pop()
      if (line === undefined || line === shown) continue
      shown = line
      const runs = JSON.parse(line) as Run[]
      await update($, view, old => ({ runs, tick: old.tick + 1, note: 'Waiting for a run to start.' }))
    }
  } catch (err) {
    note = String(err)
  }
  isFollowing = false
  await update($, view, old => ({ ...old, note: `The watcher stopped. /e2e-watch starts it again. ${note}`, runs: [] }))
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    const started = await next(e)
    await $.command.register({ name: 'e2e-watch', description: 'Show the cluster e2e runs in a pane' })
    // The pane outlives a reload, and is shown only when /e2e-watch asks for it.
    void $.ui.close({ id: PANE.id }).catch(() => {})
    return started
  })

  on('command.run', { command: 'e2e-watch' }, async $ => {
    isOpen = true
    void follow($)
    await $.ui.open(PANE)
    return { text: 'Cluster e2e pane opened.' }
  })

  on('ui.close', async ($, e, next) => {
    if (e.id === PANE.id) isOpen = false
    return next(e)
  })

  on('ui.render', { component: 'Pane', requestId: PANE.id }, async ($, e) => {
    const { Box, Text } = $.ui.resolve(e)
    const { runs, tick, note } = await read($, view)
    const isStopped = (r: Run) => r.step === 'interrupted' && r.failed.length === 0
    const mark = (r: Run) => (r.ok ? '✔' : isStopped(r) ? '■' : r.ended ? '✘' : FRAMES[tick % FRAMES.length])
    const color = (r: Run) => (r.ok ? 'success' : isStopped(r) ? 'warning' : r.ended || r.failed.length > 0 ? 'error' : 'suggestion')

    return (
      <Box flexDirection="column" gap={1}>
        {runs.length === 0 && <Text dimColor>{note}</Text>}
        {runs.map(r => (
          <Box flexDirection="column">
            <Text bold color={color(r)} wrap="truncate-end">
              {mark(r)} {r.title} {r.elapsed}
            </Text>
            <Text wrap="truncate-end">├ {r.step}</Text>
            <Box flexDirection="row">
              <Text>├ </Text>
              <Text color="success">{r.passed} passed </Text>
              <Text color="warning">{r.skipped} skipped </Text>
              <Text color={r.failed.length > 0 ? 'error' : undefined}>{r.failed.length} failed</Text>
            </Box>
            {r.failed.map(f => (
              <Text color="error" wrap="truncate-end">├ ✘ {f}</Text>
            ))}
            <Text dimColor wrap="truncate-end">└ {r.last}</Text>
          </Box>
        ))}
      </Box>
    )
  })
}
