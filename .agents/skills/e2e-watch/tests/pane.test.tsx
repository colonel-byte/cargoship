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

import { expect, test } from 'claude-code/testing'

const PANE = {
  plugin: 'e2e-watch',
  component: 'Pane',
  requestId: 'e2e-watch',
  props: {
    title: 'Cluster e2e runs',
    isFocused: false,
    bodyColumns: 50,
    placement: 'dock',
    scroll: { offset: 0, bodyRows: 20 },
    view: {},
  },
} as const

const RUN = {
  title: 'k3s (incus)',
  step: 'upgrade > Test_66',
  elapsed: '41 min',
  passed: 62,
  skipped: 5,
  failed: ['apply > Test_03'],
  last: '2s ago: waiting',
  ended: false,
  ok: false,
}

const STOPPED = { ...RUN, title: 'rke2 (incus)', step: 'interrupted', failed: [], ended: true }

test('the pane draws what the watcher wrote, split across pieces', async ($, on) => {
  const line = JSON.stringify([RUN, STOPPED]) + '\n'
  on('command.register', () => ({ value: { command: 'e2e-watch' } }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('ui.close', () => ({ value: undefined }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('process.spawn', async function* () {
    yield { stream: 'stdout', text: line.slice(0, 20) }
    yield { stream: 'stdout', text: line.slice(20) }
    // The watcher does not end while the session is open.
    await new Promise<void>(() => {})
    return { value: { code: 0, signal: null } }
  })

  await $.session.start({ cwd: '/', surface: 'terminal', isInteractive: true })
  await $.command.run({ command: 'e2e-watch', args: '' })
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  for (let i = 0; i < 50 && !(await ui.find({ type: 'Text', text: /Test_66/ })); i++) await Promise.resolve()
  expect((await ui.find({ type: 'Text', text: /Test_66/ }))?.text).toBe('├ upgrade > Test_66')
  expect(await ui.find({ type: 'Text', text: /62 passed/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /5 skipped/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /✘ apply > Test_03/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /■ rke2/ })).toBeDefined()
  await ui.unmount()
})
