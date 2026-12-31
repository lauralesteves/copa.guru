import { Link, useLocation } from 'react-router-dom';
import { getPagePath, useLocale } from '../../i18n/LocaleContext';

interface NavLinksProps {
  vertical?: boolean;
  onNavigate?: () => void;
}

const LINK_CLASS =
  'inline-flex items-center gap-1.5 whitespace-nowrap text-white/80 hover:text-copa-gold text-sm font-semibold tracking-wide uppercase transition-colors';

function PredictionsIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className="w-4 h-4 shrink-0"
      aria-hidden="true"
    >
      <path d="M12 20h9M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
    </svg>
  );
}

/** Links to the home sections, from any page, and to the predictions area. */
export function NavLinks({ vertical = false, onNavigate }: NavLinksProps) {
  const { t, basePath } = useLocale();
  const isHome = getPagePath(useLocation().pathname) === '/';

  const sections = [
    { label: t.nav.groups, hash: '#grupos' },
    { label: t.nav.knockout, hash: '#mata-mata' },
    { label: t.nav.worldMap, hash: '#mapa-mundial' },
    { label: t.nav.teams, hash: '#selecoes' },
    { label: t.nav.compare, hash: '#comparar' },
  ];

  return (
    <div className={`flex ${vertical ? 'flex-col gap-4' : 'items-center'}`}>
      {sections.map(({ label, hash }) => (
        <span key={hash} className={vertical ? '' : 'flex items-center'}>
          {isHome ? (
            <a href={hash} onClick={onNavigate} className={LINK_CLASS}>
              {label}
            </a>
          ) : (
            <Link
              to={`${basePath || '/'}${hash}`}
              onClick={onNavigate}
              className={LINK_CLASS}
            >
              {label}
            </Link>
          )}
          {!vertical && (
            <span className="text-white/20 mx-1.5 2xl:mx-3">·</span>
          )}
        </span>
      ))}
      <Link
        to={`${basePath}/palpites`}
        onClick={onNavigate}
        className={LINK_CLASS}
      >
        <PredictionsIcon />
        {t.nav.predictions}
      </Link>
    </div>
  );
}
