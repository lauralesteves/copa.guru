import { useState } from 'react';
import { initials } from './leaderboardUtils';

interface PlayerAvatarProps {
  name: string;
  picture?: string;
  size?: 'sm' | 'lg';
}

const SIZES = {
  sm: 'w-10 h-10 text-sm',
  lg: 'w-20 h-20 text-2xl',
};

/** User photo, falling back to the name initials when missing or broken. */
export function PlayerAvatar({
  name,
  picture,
  size = 'sm',
}: PlayerAvatarProps) {
  const [failed, setFailed] = useState(false);
  const sizeClass = SIZES[size];

  if (!picture || failed) {
    return (
      <span
        aria-hidden="true"
        className={`${sizeClass} shrink-0 rounded-full bg-copa-purple-light text-copa-gold font-semibold flex items-center justify-center`}
      >
        {initials(name)}
      </span>
    );
  }

  return (
    <img
      src={picture}
      alt=""
      referrerPolicy="no-referrer"
      loading="lazy"
      onError={() => setFailed(true)}
      className={`${sizeClass} shrink-0 rounded-full object-cover bg-copa-purple-light`}
    />
  );
}
