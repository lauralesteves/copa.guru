import { Link } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';
import { useLocale } from '../../i18n/LocaleContext';
import { LOGIN_REDIRECT_PATH } from '../../lib/googleAuth';
import { UserAvatar } from '../Auth/UserAvatar';

interface UserMenuProps {
  onNavigate?: () => void;
}

/** Avatar, first name and sign-out of the logged-in user. Renders nothing otherwise. */
export function UserMenu({ onNavigate }: UserMenuProps) {
  const { t } = useLocale();
  const { user, logout } = useAuth();

  if (!user) return null;
  const firstName = user.name.trim().split(/\s+/)[0] || user.name;

  return (
    <div className="flex items-center gap-3">
      <Link
        to={LOGIN_REDIRECT_PATH}
        onClick={onNavigate}
        title={user.name}
        className="flex items-center gap-2 text-white/90 hover:text-copa-gold text-sm font-semibold transition-colors min-w-0"
      >
        <UserAvatar user={user} />
        <span className="truncate max-w-[10rem]">{firstName}</span>
      </Link>
      <button
        type="button"
        onClick={() => {
          onNavigate?.();
          logout();
        }}
        className="text-white/60 hover:text-copa-red text-xs font-semibold uppercase tracking-wide transition-colors cursor-pointer"
      >
        {t.auth.logout}
      </button>
    </div>
  );
}
