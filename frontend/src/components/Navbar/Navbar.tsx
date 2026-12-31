import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';
import { useLocale } from '../../i18n/LocaleContext';
import { LOGIN_REDIRECT_PATH } from '../../lib/googleAuth';
import { UserAvatar } from '../Auth/UserAvatar';
import { LanguageFlag } from './LanguageFlag';
import { MobileMenu } from './MobileMenu';
import { NavLinks } from './NavLinks';
import { SocialIcons } from './SocialIcons';
import { UserMenu } from './UserMenu';

interface NavbarProps {
  onLogoTap?: () => void;
}

export function Navbar({ onLogoTap }: NavbarProps) {
  const [scrolled, setScrolled] = useState(false);
  const { t, basePath } = useLocale();
  const { status, user } = useAuth();

  useEffect(() => {
    function handleScroll() {
      setScrolled(window.scrollY > 50);
    }
    window.addEventListener('scroll', handleScroll, { passive: true });
    return () => window.removeEventListener('scroll', handleScroll);
  }, []);

  return (
    <nav
      className={`fixed top-0 left-0 right-0 z-50 transition-all duration-300 ${
        scrolled
          ? 'bg-copa-dark/90 backdrop-blur-md py-2 shadow-lg shadow-black/20'
          : 'bg-transparent py-4'
      }`}
    >
      <div className="flex items-center px-6 pr-[80px]">
        <div className="flex items-center gap-2">
          {/* biome-ignore lint/a11y/useKeyWithClickEvents: hidden easter egg, the link beside it goes home */}
          <img
            src="/images/logo.webp"
            alt=""
            className="w-8 h-8 md:w-10 md:h-10 cursor-pointer"
            onClick={(e) => {
              e.preventDefault();
              onLogoTap?.();
            }}
          />
          <Link
            to={basePath || '/'}
            className="font-display text-copa-gold text-3xl md:text-4xl xl:text-3xl 2xl:text-4xl tracking-wider hover:text-copa-gold-light transition-colors"
          >
            COPA.GURU
          </Link>
        </div>

        <div className="hidden xl:flex items-center ml-auto gap-3 2xl:gap-6">
          <NavLinks />
          <div className="border-l border-white/20 h-5" />
          <SocialIcons />
          <div className="border-l border-white/20 h-5" />
          <LanguageFlag />
          {status !== 'loading' && (
            <>
              <div className="border-l border-white/20 h-5" />
              <UserMenu />
            </>
          )}
        </div>

        <div className="ml-auto xl:hidden flex items-center gap-2">
          {status !== 'loading' && (
            <Link
              to={`${basePath}${LOGIN_REDIRECT_PATH}`}
              aria-label={user?.name}
              className="max-[359px]:hidden text-sm font-semibold text-copa-gold hover:text-copa-gold-light transition-colors"
            >
              {user ? <UserAvatar user={user} /> : t.auth.signIn}
            </Link>
          )}
          <MobileMenu />
        </div>
      </div>
    </nav>
  );
}
