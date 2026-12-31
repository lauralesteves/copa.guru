import { useState } from 'react';
import { LanguageFlag } from './LanguageFlag';
import { NavLinks } from './NavLinks';
import { SocialIcons } from './SocialIcons';
import { UserMenu } from './UserMenu';

function HamburgerIcon() {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="currentColor"
      className="w-6 h-6"
      aria-hidden="true"
    >
      <path
        fillRule="evenodd"
        d="M3 6.75A.75.75 0 0 1 3.75 6h16.5a.75.75 0 0 1 0 1.5H3.75A.75.75 0 0 1 3 6.75ZM3 12a.75.75 0 0 1 .75-.75h16.5a.75.75 0 0 1 0 1.5H3.75A.75.75 0 0 1 3 12Zm0 5.25a.75.75 0 0 1 .75-.75h16.5a.75.75 0 0 1 0 1.5H3.75a.75.75 0 0 1-.75-.75Z"
        clipRule="evenodd"
      />
    </svg>
  );
}

function CloseIcon() {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="currentColor"
      className="w-6 h-6"
      aria-hidden="true"
    >
      <path
        fillRule="evenodd"
        d="M5.47 5.47a.75.75 0 0 1 1.06 0L12 10.94l5.47-5.47a.75.75 0 1 1 1.06 1.06L13.06 12l5.47 5.47a.75.75 0 1 1-1.06 1.06L12 13.06l-5.47 5.47a.75.75 0 0 1-1.06-1.06L10.94 12 5.47 6.53a.75.75 0 0 1 0-1.06Z"
        clipRule="evenodd"
      />
    </svg>
  );
}

export function MobileMenu() {
  const [isOpen, setIsOpen] = useState(false);

  return (
    <div className="xl:hidden">
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        className="text-white p-2"
        aria-label={isOpen ? 'Close menu' : 'Open menu'}
      >
        {isOpen ? <CloseIcon /> : <HamburgerIcon />}
      </button>

      <div
        className={`absolute top-full left-0 right-0 bg-copa-dark/95 backdrop-blur-md overflow-hidden transition-all duration-300 ease-in-out ${
          isOpen ? 'max-h-[32rem] opacity-100' : 'invisible max-h-0 opacity-0'
        }`}
      >
        <div className="px-6 py-5 flex flex-col gap-4">
          <UserMenu onNavigate={() => setIsOpen(false)} />
          <NavLinks vertical onNavigate={() => setIsOpen(false)} />
          <div className="border-t border-white/20 pt-4 flex items-center gap-4">
            <SocialIcons />
            <LanguageFlag />
          </div>
        </div>
      </div>
    </div>
  );
}
