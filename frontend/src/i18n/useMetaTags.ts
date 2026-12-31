import { useEffect, useLayoutEffect } from 'react';
import { useLocale } from './LocaleContext';
import type { Translations } from './translations';

export function useMetaTags(t: Translations) {
  // Layout effect: runs before usePageTitle of the page inside the layout,
  // which would otherwise lose its title when the language changes.
  useLayoutEffect(() => {
    document.documentElement.lang = t.lang;
    document.title = t.siteTitle;

    const tags: Record<string, string> = {
      'meta[name="description"]': t.metaDescription,
      'meta[property="og:title"]': t.siteTitle,
      'meta[property="og:description"]': t.metaDescription,
      'meta[name="twitter:title"]': t.siteTitle,
      'meta[name="twitter:description"]': t.metaDescription,
    };

    for (const [selector, content] of Object.entries(tags)) {
      const el = document.querySelector(selector);
      if (el) el.setAttribute('content', content);
    }
  }, [t]);
}

/** Title of the current page; back to the site title when it unmounts. */
export function usePageTitle(title: string) {
  const { t } = useLocale();
  useEffect(() => {
    document.title = title;
    return () => {
      document.title = t.siteTitle;
    };
  }, [title, t]);
}
