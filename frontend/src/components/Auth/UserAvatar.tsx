import { useState } from 'react';
import { useLocale } from '../../i18n/LocaleContext';
import type { UserDTO } from '../../types/api';

interface UserAvatarProps {
  user: Pick<UserDTO, 'name' | 'picture'>;
  /** Tailwind size classes, e.g. "w-8 h-8 text-xs". */
  className?: string;
}

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  const first = parts[0]?.[0] ?? '?';
  const last = parts.length > 1 ? parts[parts.length - 1][0] : '';
  return `${first}${last}`.toUpperCase();
}

/** Google profile photo, falling back to the initials when there is none. */
export function UserAvatar({
  user,
  className = 'w-8 h-8 text-xs',
}: UserAvatarProps) {
  const { t } = useLocale();
  const [failed, setFailed] = useState(false);
  const alt = t.auth.avatarAlt.replace('%name', user.name);

  if (user.picture && !failed) {
    return (
      <img
        src={user.picture}
        alt={alt}
        referrerPolicy="no-referrer"
        onError={() => setFailed(true)}
        className={`${className} rounded-full object-cover border border-copa-gold/40 shrink-0`}
      />
    );
  }

  return (
    <span
      role="img"
      aria-label={alt}
      className={`${className} rounded-full bg-copa-purple-light border border-copa-gold/40 text-copa-gold font-semibold flex items-center justify-center shrink-0`}
    >
      {initials(user.name)}
    </span>
  );
}
