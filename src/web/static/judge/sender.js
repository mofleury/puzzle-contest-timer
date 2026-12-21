// When the judge page sends its outbox: at once on each trigger, then again retryMs after a send that left something
// unsent, as long as the judge is not signed out and the page is visible. The page does the sending itself and gives
// the clock, so a test can drive time.

// makeSender takes:
// - ready(): the page can send now (signed in, no send under way);
// - hasUnsent(), signedOut(), visible();
// - sendOnce(): sends one batch; resolves true when items queued during it are left to send at once.
export function makeSender({ retryMs, clock, ready, hasUnsent, signedOut, visible, sendOnce }) {
  let retryTimer = 0;

  // The laptop would answer signed out again until the judge signs in, which sends everything.
  function retryLater() {
    clock.clearTimeout(retryTimer);
    if (signedOut() || !hasUnsent()) return;
    retryTimer = clock.setTimeout(() => {
      if (visible()) send();
    }, retryMs);
  }

  async function send() {
    if (!ready() || !hasUnsent()) return;
    try {
      if (await sendOnce()) await send();
    } finally {
      retryLater();
    }
  }

  return { send };
}
