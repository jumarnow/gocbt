export function isFullscreenActive() {
  return Boolean(
    document.fullscreenElement ||
      document.webkitFullscreenElement ||
      document.mozFullScreenElement ||
      document.msFullscreenElement
  );
}

export async function requestDocumentFullscreen() {
  if (isFullscreenActive()) return true;
  const el = document.documentElement;
  const req =
    el.requestFullscreen ||
    el.webkitRequestFullscreen ||
    el.mozRequestFullScreen ||
    el.msRequestFullscreen;
  if (!req) {
    throw new Error('Browser Anda tidak mendukung mode layar penuh (full-screen).');
  }
  await req.call(el);
  return isFullscreenActive();
}
