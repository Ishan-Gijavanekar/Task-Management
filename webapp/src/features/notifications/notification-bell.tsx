import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { api } from '../../api/client'
import { errorMessage } from '../../api/errors'

export function NotificationBell() {
  const [open, setOpen] = useState(false)
  const wrapper = useRef<HTMLDivElement>(null)
  const queryClient = useQueryClient()
  const count = useQuery({
    queryKey: ['notifications', 'unread-count'],
    queryFn: ({ signal }) => api.getUnreadNotificationCount(signal),
    refetchInterval: 60_000,
    refetchOnWindowFocus: true,
  })
  const recent = useQuery({
    queryKey: ['notifications', 'recent'],
    queryFn: ({ signal }) => api.listNotifications(false, signal),
    enabled: open,
  })
  const markAll = useMutation({
    mutationFn: () => api.markNotificationsRead(),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: ['notifications'] }),
  })
  useEffect(() => {
    if (!open) return
    const close = (event: MouseEvent) => {
      if (!wrapper.current?.contains(event.target as Node)) setOpen(false)
    }
    const escape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', escape)
    return () => {
      document.removeEventListener('mousedown', close)
      document.removeEventListener('keydown', escape)
    }
  }, [open])
  const unread = count.data?.count ?? 0
  return (
    <div className="notification-bell" ref={wrapper}>
      <button
        type="button"
        onClick={() => setOpen((value) => !value)}
        aria-expanded={open}
        aria-haspopup="dialog"
        aria-label={`Notifications, ${unread} unread`}
      >
        <svg
          width="19"
          height="19"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.5"
          aria-hidden="true"
        >
          <path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9" />
          <path d="M10 21h4" />
        </svg>
        <span>Notifications</span>
        {unread > 0 && (
          <strong aria-hidden="true">{unread > 99 ? '99+' : unread}</strong>
        )}
      </button>
      {open && (
        <section
          className="notification-popover"
          role="dialog"
          aria-label="Recent notifications"
        >
          <header>
            <b>Notifications</b>
            <button
              type="button"
              disabled={!unread || markAll.isPending}
              onClick={() => markAll.mutate()}
            >
              Mark all read
            </button>
          </header>
          {recent.isLoading ? (
            <p>Loading…</p>
          ) : recent.isError ? (
            <p role="alert">{errorMessage(recent.error)}</p>
          ) : recent.data?.notifications.length ? (
            <div>
              {recent.data.notifications.slice(0, 6).map((item) => (
                <Link
                  key={item.id}
                  to={
                    item.taskId
                      ? `/tasks?task=${item.taskId}`
                      : '/notifications'
                  }
                  onClick={() => setOpen(false)}
                  className={item.readAt ? '' : 'unread'}
                >
                  <b>{item.title || item.type.replaceAll('_', ' ')}</b>
                  <span>{item.message}</span>
                </Link>
              ))}
            </div>
          ) : (
            <p>You're all caught up.</p>
          )}
          <Link
            className="notification-popover-footer"
            to="/notifications"
            onClick={() => setOpen(false)}
          >
            View all notifications
          </Link>
        </section>
      )}
    </div>
  )
}
