import { Link } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';
import { useLocale } from '../../i18n/LocaleContext';
import { LOGIN_REDIRECT_PATH } from '../../lib/googleAuth';
import { UserAvatar } from '../Auth/UserAvatar';

interface UserMenuProps {
  onNavigate?: () => void;
}

/** Avatar, first name and sign-out of the logged-in user, or a sign-in link. */
export function UserMenu({ onNavigate }: UserMenuProps) {
  const { t, basePath } = useLocale();
  const { status, user, logout } = useAuth();
  const predictionsPath = `${basePath}${LOGIN_REDIRECT_PATH}`;

  // Neither state is right while a stored session is being restored.
  if (status === 'loading') return null;
  if (!user) {
    return (
      <Link
        to={predictionsPath}
        onClick={onNavigate}
        className="whitespace-nowrap text-copa-gold hover:text-copa-gold-light text-sm font-semibold uppercase tracking-wide transition-colors"
      >
        {t.auth.signIn}
      </Link>
    );
  }
  const firstName = user.name.trim().split(/\s+/)[0] || user.name;

  return (
    <div className="flex items-center gap-3">
      <Link
        to={predictionsPath}
        onClick={onNavigate}
        title={user.name}
        className="flex items-center gap-2 text-white/90 hover:text-copa-gold text-sm font-semibold transition-colors min-w-0"
      >
        <UserAvatar user={user} />
        {/* No room for the name next to the links on smaller desktops. */}
        <span className="truncate max-w-[10rem] xl:hidden 2xl:inline">
          {firstName}
        </span>
      </Link>
      <button
        type="button"
        onClick={() => {
          onNavigate?.();
          logout();
        }}
        className="whitespace-nowrap text-white/60 hover:text-copa-red text-xs font-semibold uppercase tracking-wide transition-colors cursor-pointer"
      >
        {t.auth.logout}
      </button>
    </div>
  );
}
