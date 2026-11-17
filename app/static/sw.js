self.addEventListener('push', (event) => {
  const data = event.data ? event.data.json() : {};
  const shown = self.registration.showNotification(data.title || 'Tepati', {
    data: { link: data.link || '/app', id: data.id || '' },
  });
  const acknowledged = data.id
    ? fetch(`/api/notifications/${data.id}/delivered`, { method: 'POST' }).catch(() => undefined)
    : Promise.resolve();
  event.waitUntil(Promise.all([shown, acknowledged]));
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  event.waitUntil(self.clients.openWindow(event.notification.data.link));
});
