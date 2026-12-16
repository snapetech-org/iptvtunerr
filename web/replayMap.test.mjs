import test from 'node:test'
import assert from 'node:assert/strict'
import { parseReplayMap, toOriginal } from './src/pages/replayMap.ts'
test('jump at a segment boundary, clamp encoder padding and reject wrong recordings', () => {
  const text = JSON.stringify({
    schema: 'ng-replay-v1',
    cutBytes: 12,
    fullBytes: 43,
    segments: [
      { at: 0, source: 2, end: 10 },
      { at: 8.2, source: 20, end: 22 },
    ],
  })
  const map = parseReplayMap(text, 12, 43)
  assert.equal(toOriginal(map, 8.1), 10)
  assert.equal(toOriginal(map, 8.2), 20)
  assert.equal(toOriginal(map, 9.2), 21)
  assert.throws(() => parseReplayMap(text, 12, 77))
  assert.throws(() => parseReplayMap(text.replace('8.2', '0'), 12, 43))
})
