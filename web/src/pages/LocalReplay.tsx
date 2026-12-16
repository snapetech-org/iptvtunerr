import { useEffect, useState, useRef } from 'react'
import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { parseReplayMap, toOriginal } from './replayMap'

function Choice({
  label,
  accept,
  choose,
  ready,
}: {
  label: string
  accept: string
  choose: (file: File) => void
  ready: boolean
}) {
  const input = useRef<HTMLInputElement>(null)
  return (
    <>
      <input
        type="file"
        hidden
        ref={input}
        accept={accept}
        onChange={(e) => {
          const file = e.currentTarget.files?.[0]
          if (file) choose(file)
          e.currentTarget.value = ''
        }}
      />
      <Button variant="light" onClick={() => input.current?.click()}>
        {label}
        {ready ? ' ✓' : ''}
      </Button>
    </>
  )
}
export function LocalReplay() {
  const [cut, setCut] = useState<File>()
  const [full, setFull] = useState<File>()
  const [map, setMap] = useState<File>()
  const [timeline, setTimeline] = useState<ReturnType<typeof parseReplayMap>>(
    [],
  )
  const [problem, setProblem] = useState('')
  const [playing, play] = useState<{ file: File; start: number }>()
  const video = useRef<HTMLVideoElement>(null)
  useEffect(() => {
    let active = true
    play(undefined)
    setTimeline([])
    setProblem('')
    if (cut && full && map) {
      const load = async () => {
        if (map.size > 2000000) throw Error()
        const parsed = parseReplayMap(await map.text(), cut.size, full.size)
        if (active) setTimeline(parsed)
      }
      load().catch(() => {
        if (active)
          setProblem('Choose the map and matching files from the same replay.')
      })
    }
    return () => {
      active = false
    }
  }, [cut, full, map])
  useEffect(() => {
    const player = video.current
    if (!playing || !player) return
    const url = URL.createObjectURL(playing.file)
    player.src = url
    player.onloadedmetadata = () => {
      if (playing.start >= player.duration) {
        setProblem('The replay time is outside this recording.')
        return
      }
      player.currentTime = playing.start
      void player.play().catch(() => {})
    }
    return () => {
      player.pause()
      player.onloadedmetadata = null
      player.removeAttribute('src')
      URL.revokeObjectURL(url)
    }
  }, [playing])
  return (
    <Stack>
      <Text>
        Choose local recordings to watch here. The replay map from Condensearr
        lets you switch from a highlight to the full game. No files are
        uploaded.
      </Text>
      <Group>
        <Choice
          label="Condensed video"
          accept="video/*"
          choose={setCut}
          ready={!!cut}
        />
        <Choice
          label="Full recording"
          accept="video/*"
          choose={setFull}
          ready={!!full}
        />
        <Choice
          label="Replay map"
          accept=".json"
          choose={setMap}
          ready={!!map}
        />
      </Group>
      <Group>
        <Button
          disabled={!cut}
          onClick={() => cut && play({ file: cut, start: 0 })}
        >
          Watch condensed
        </Button>
        <Button
          disabled={!full}
          onClick={() => full && play({ file: full, start: 0 })}
        >
          Watch full game
        </Button>
        {playing && playing.file === cut && full && timeline.length > 0 && (
          <Button
            onClick={() =>
              play({
                file: full,
                start: toOriginal(timeline, video.current?.currentTime ?? 0),
              })
            }
          >
            Continue in full game
          </Button>
        )}
      </Group>
      {problem && <Alert color="red">{problem}</Alert>}
      {playing && (
        <video
          style={{ maxHeight: '50vh', width: '100%' }}
          aria-label="Game replay"
          ref={video}
          playsInline
          controls
          onError={() =>
            setProblem(
              'Unable to play this recording. Try a browser-compatible MP4.',
            )
          }
        />
      )}
    </Stack>
  )
}
