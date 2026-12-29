import { LANGUAGES, language, setLanguage, t } from '../i18n'
import {
  NavLink,
  Stack,
  Text,
  Group,
  Box,
  Divider,
  ActionIcon,
  Tooltip,
  Kbd,
  UnstyledButton,
  NativeSelect,
} from '@mantine/core'
import {
  IconPlaylistAdd,
  IconMovie,
  IconAntenna,
  IconCalendarTime,
  IconBallFootball,
  IconRecordMail,
  IconChartBar,
  IconPuzzle,
  IconUsers,
  IconPhoto,
  IconSettings,
  IconLogout,
  IconNetwork,
  IconSearch,
} from '@tabler/icons-react'
import { useNavigate, useLocation } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { boot, api } from '../api/client'

const NAV_ITEMS = [
  { path: '/channels',     label: t('Channels'),       Icon: IconPlaylistAdd  },
  { path: '/vods',         label: t('VODs'),            Icon: IconMovie        },
  { path: '/m3u-epg',     label: t('M3U & EPG'),       Icon: IconAntenna      },
  { path: '/tv-guide',    label: t('TV Guide'),         Icon: IconCalendarTime },
  { path: '/sports',      label: t('Sports'),           Icon: IconBallFootball },
  { path: '/dvr',         label: t('DVR'),              Icon: IconRecordMail   },
  { path: '/stats',       label: t('Stats'),            Icon: IconChartBar     },
  { path: '/plugins',     label: t('Plugins'),          Icon: IconPuzzle       },
  { path: '/users',       label: t('Users'),            Icon: IconUsers        },
  { path: '/logos',       label: t('Logo Manager'),     Icon: IconPhoto        },
  { path: '/settings',    label: t('Settings'),         Icon: IconSettings     },
]

export function AppNav({ onOpenPalette }: { onOpenPalette?: () => void }) {
  const navigate = useNavigate()
  const location = useLocation()
  const { user, port } = boot()

  const { data: discover } = useQuery({
    queryKey: ['discover'],
    queryFn: () => api.get<{ LocalIP?: string; FriendlyName?: string }>('/api/discover.json'),
    staleTime: 5 * 60_000,
    retry: false,
  })

  const tunerAddr = discover?.LocalIP
    ? `${discover.LocalIP}:${port}`
    : `localhost:${port}`

  return (
    <Stack h="100%" justify="space-between" gap={0}>
      <Box>
        <Box px="md" py="sm">
          <Text fw={700} size="lg" c="teal">{t('IPTV Tunerr')}</Text>
        </Box>
        <Divider />
        <Box px="xs" pt="xs">
          <Tooltip label={<Group gap={4}><Kbd size="xs">{t('Ctrl')}</Kbd><Kbd size="xs">K</Kbd></Group>} position="right">
            <UnstyledButton
              onClick={onOpenPalette}
              style={{
                width: '100%',
                padding: '6px 8px',
                borderRadius: 'var(--mantine-radius-sm)',
                border: '1px solid var(--mantine-color-dark-4)',
                color: 'var(--mantine-color-dimmed)',
                display: 'flex',
                alignItems: 'center',
                gap: 6,
              }}
            >
              <IconSearch size={13} />
              <Text size="xs" c="dimmed" style={{ flex: 1 }}>{t('Navigate…')}</Text>
              <Kbd size="xs">⌘K</Kbd>
            </UnstyledButton>
          </Tooltip>
        </Box>
        <Divider mt="xs" />
        <Stack gap={2} p="xs">
          {NAV_ITEMS.map(({ path, label, Icon }) => (
            <NavLink
              key={path}
              label={label}
              leftSection={<Icon size={16} stroke={1.5} />}
              active={location.pathname.startsWith(path)}
              onClick={() => navigate(path)}
            />
          ))}
        </Stack>
      </Box>

      <Box>
        <Divider />
        <Box px="md" py="sm">
          <NativeSelect
            size="xs"
            mb="xs"
            aria-label={t('Language')}
            value={language()}
            onChange={e => setLanguage(e.currentTarget.value)}
            data={Object.entries(LANGUAGES).map(([value, label]) => ({ value, label }))}
          />
          <Group justify="space-between" align="center">
            <Stack gap={2}>
              <Tooltip label={t('Tuner at {0}', tunerAddr)} position="right">
                <Group gap={6} style={{ cursor: 'default' }}>
                  <IconNetwork size={12} stroke={1.5} />
                  <Text size="xs" c="dimmed">{tunerAddr}</Text>
                </Group>
              </Tooltip>
              <Text size="xs" c="dimmed" truncate maw={140}>{user || 'admin'}</Text>
            </Stack>
            <Tooltip label={t('Sign out')}>
              <ActionIcon
                variant="subtle"
                color="red"
                size="sm"
                component="a"
                href="/logout"
              >
                <IconLogout size={14} stroke={1.5} />
              </ActionIcon>
            </Tooltip>
          </Group>
        </Box>
      </Box>
    </Stack>
  )
}
