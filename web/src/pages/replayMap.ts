type Segment = { source: number; end: number; at: number }
export function parseReplayMap(
  text: string,
  cut: number,
  full: number,
): Segment[] {
  if (text.length > 2000000) throw Error()
  const map = JSON.parse(text)
  if (
    map?.schema !== 'ng-replay-v1' ||
    map.cutBytes !== cut ||
    map.fullBytes !== full ||
    !Array.isArray(map.segments) ||
    map.segments.length < 1 ||
    map.segments.length > 20000 ||
    map.segments[0]?.at !== 0
  )
    throw Error()
  let last = -1,
    end = 0
  for (const s of map.segments) {
    if (
      ![s.at, s.source, s.end].every(Number.isFinite) ||
      s.at <= last ||
      s.source < end ||
      s.end <= s.source
    )
      throw Error()
    last = s.at
    end = s.end
  }
  return map.segments
}
export function toOriginal(map: Segment[], seconds: number) {
  const found = map.filter((s) => s.at <= seconds).slice(-1)[0]
  if (!found) return 0
  return Math.min(found.end, found.source + seconds - found.at)
}
