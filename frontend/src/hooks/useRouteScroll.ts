import { useEffect, useRef } from 'react';
import { useLocation, useNavigationType } from 'react-router-dom';
import { getPagePath } from '../i18n/LocaleContext';

/** How long the target section is followed while the page is still loading. */
const SETTLE_MS = 5000;
const USER_SCROLL_EVENTS = ['wheel', 'touchstart', 'pointerdown', 'keydown'];

/**
 * Starts each page at the top. Changing the language keeps the position, and
 * so does going back or forward, which the browser restores.
 */
export function useScrollToTop() {
  const { pathname, hash } = useLocation();
  const navigationType = useNavigationType();
  const page = getPagePath(pathname);
  const previous = useRef(page);

  useEffect(() => {
    if (previous.current === page) return;
    previous.current = page;
    if (navigationType !== 'POP' && !hash) {
      window.scrollTo({ top: 0, behavior: 'instant' });
    }
  }, [page, navigationType, hash]);
}

/**
 * Scrolls to the section in the URL hash when the page opens. The sections
 * load lazily and push each other down, so the target is realigned until the
 * page settles or the user takes over. Clicks on hash links within the page
 * are left to the browser.
 */
export function useScrollToHash() {
  const { pathname, hash } = useLocation();

  // biome-ignore lint/correctness/useExhaustiveDependencies: only when the page opens, not on every hash change
  useEffect(() => {
    const id = hash.slice(1);
    if (!id) return;

    const observer = new ResizeObserver(() => {
      document.getElementById(id)?.scrollIntoView({ behavior: 'instant' });
    });
    const stop = () => {
      observer.disconnect();
      clearTimeout(timer);
      for (const event of USER_SCROLL_EVENTS) {
        window.removeEventListener(event, stop);
      }
    };
    const timer = setTimeout(stop, SETTLE_MS);
    for (const event of USER_SCROLL_EVENTS) {
      window.addEventListener(event, stop, { passive: true });
    }
    observer.observe(document.body);
    return stop;
  }, [pathname]);
}
