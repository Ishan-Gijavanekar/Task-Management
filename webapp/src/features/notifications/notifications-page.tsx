import './notifications.css'
import { useState } from 'react'
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { api } from '../../api/client'
import { errorMessage } from '../../api/errors'
import type { NotificationPreferences } from '../../api/types'

const preferenceOptions = [
  {
    key: 'mentions',
    label: 'Mentions',
    description: 'Notify me when someone mentions me in a task comment.',
  },
  {
    key: 'taskUpdates',
    label: 'Task updates',
    description: 'Notify me when tasks I follow are changed.',
  },
  {
    key: 'emailEnabled',
    label: 'Email notifications (not configured)',
    description:
      'Available after a verified email delivery provider is configured.',
  },
] as const

export function NotificationsPage() {
  const [unreadOnly, setUnreadOnly] = useState(false)
  const queryClient = useQueryClient()
  const notificationKey = ['notifications', 'feed', unreadOnly]
  const preferenceKey = ['notification-preferences']
  const notifications = useInfiniteQuery({
    queryKey: notificationKey,
    queryFn: ({ signal, pageParam }) =>
      api.listNotifications(unreadOnly, signal, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (page) => page.nextCursor,
  })
  const unreadCount = useQuery({
    queryKey: ['notifications', 'unread-count'],
    queryFn: ({ signal }) => api.getUnreadNotificationCount(signal),
    refetchInterval: 60_000,
  })
  const preferences = useQuery({
    queryKey: preferenceKey,
    queryFn: ({ signal }) => api.getNotificationPreferences(signal),
  })
  const markRead = useMutation({
    mutationFn: (id?: string) => api.markNotificationsRead(id),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: ['notifications'] }),
  })
  const savePreferences = useMutation({
    mutationFn: api.updateNotificationPreferences,
    onMutate: async (next) => {
      await queryClient.cancelQueries({ queryKey: preferenceKey })
      const previous =
        queryClient.getQueryData<NotificationPreferences>(preferenceKey)
      queryClient.setQueryData<NotificationPreferences>(
        preferenceKey,
        (current) => (current ? { ...current, ...next } : current),
      )
      return previous
    },
    onError: (_, __, previous) =>
      queryClient.setQueryData(preferenceKey, previous),
    onSuccess: (updated) => queryClient.setQueryData(preferenceKey, updated),
  })
  const items =
    notifications.data?.pages.flatMap((page) => page.notifications) ?? []
  const unread = unreadCount.data?.count ?? 0

  return (
    <div className="page notifications-page">
      <header className="page-header notifications-header">
        <div>
          <p className="eyebrow">Updates</p>
          <h1>Notifications</h1>
          <p>Mentions and task signals that need your attention.</p>
        </div>
        <div className="notification-actions">
          <span>{unread ? `${unread} unread` : 'All caught up'}</span>
          <button
            className="button secondary"
            type="button"
            disabled={!unread || markRead.isPending}
            onClick={() => markRead.mutate(undefined)}
          >
            {markRead.isPending ? 'Marking…' : 'Mark all read'}
          </button>
        </div>
      </header>
      <div className="notifications-layout">
        <section
          className="panel notification-inbox"
          aria-labelledby="inbox-title"
        >
          <div className="panel-heading notification-section-heading">
            <div>
              <h2 id="inbox-title">Inbox</h2>
              <p>Recent activity across your workspace.</p>
            </div>
            <div
              className="notification-tabs"
              role="tablist"
              aria-label="Notification filter"
            >
              <button
                type="button"
                role="tab"
                aria-selected={!unreadOnly}
                onClick={() => setUnreadOnly(false)}
              >
                All
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={unreadOnly}
                onClick={() => setUnreadOnly(true)}
              >
                Unread
              </button>
            </div>
          </div>
          {markRead.isError && (
            <div className="notice error" role="alert">
              {errorMessage(markRead.error)}
            </div>
          )}
          {notifications.isLoading ? (
            <div className="notification-loading">
              <span className="spinner" />
              <span>Loading notifications…</span>
            </div>
          ) : notifications.isError ? (
            <div className="notice error" role="alert">
              {errorMessage(notifications.error)}
              <button
                type="button"
                onClick={() => void notifications.refetch()}
              >
                Retry
              </button>
            </div>
          ) : items.length ? (
            <div className="notification-list">
              {items.map((item) => (
                <Link
                  className={item.readAt ? '' : 'unread'}
                  key={item.id}
                  to={
                    item.taskId
                      ? `/tasks?task=${item.taskId}`
                      : '/notifications'
                  }
                  onClick={() => !item.readAt && markRead.mutate(item.id)}
                >
                  <span className="notification-icon" aria-hidden="true">
                    {item.type.toLocaleLowerCase().includes('mention')
                      ? '@'
                      : '✓'}
                  </span>
                  <span className="notification-copy">
                    <strong>{item.title || item.message}</strong>
                    <small>{item.message}</small>
                    <span>
                      {item.type.replaceAll('_', ' ')}
                      <span aria-hidden="true"> · </span>
                      <time dateTime={item.createdAt}>
                        {new Intl.DateTimeFormat(undefined, {
                          dateStyle: 'medium',
                          timeStyle: 'short',
                        }).format(new Date(item.createdAt))}
                      </time>
                    </span>
                  </span>
                  {!item.readAt && (
                    <span className="unread-dot">
                      <span className="sr-only">Unread</span>
                    </span>
                  )}
                </Link>
              ))}
            </div>
          ) : (
            <div className="notification-empty">
              <span aria-hidden="true">✓</span>
              <h2>You’re all caught up</h2>
              <p>New mentions and task updates will appear here.</p>
            </div>
          )}
          {notifications.hasNextPage && (
            <button
              className="notification-load-more"
              type="button"
              disabled={notifications.isFetchingNextPage}
              onClick={() => void notifications.fetchNextPage()}
            >
              {notifications.isFetchingNextPage ? 'Loading…' : 'Load more'}
            </button>
          )}
        </section>
        <section
          className="panel preference-panel"
          aria-labelledby="preferences-title"
        >
          <div className="notification-section-heading">
            <h2 id="preferences-title">Preferences</h2>
            <p>Choose how you want to stay informed.</p>
          </div>
          {preferences.isLoading ? (
            <div className="notification-loading">
              <span className="spinner" />
              <span>Loading preferences…</span>
            </div>
          ) : preferences.isError ? (
            <div className="notice error" role="alert">
              {errorMessage(preferences.error)}
            </div>
          ) : preferences.data ? (
            <div className="preference-list">
              {preferenceOptions.map(({ key, label, description }) => (
                <label key={key}>
                  <span>
                    <strong>{label}</strong>
                    <small>{description}</small>
                  </span>
                  <input
                    type="checkbox"
                    role="switch"
                    checked={preferences.data[key]}
                    disabled={
                      savePreferences.isPending || key === 'emailEnabled'
                    }
                    onChange={(event) =>
                      savePreferences.mutate({ [key]: event.target.checked })
                    }
                  />
                </label>
              ))}
            </div>
          ) : null}
          {savePreferences.isError && (
            <div className="notice error" role="alert">
              {errorMessage(savePreferences.error)}
            </div>
          )}
        </section>
      </div>
    </div>
  )
}
