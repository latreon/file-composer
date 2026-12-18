import Image from 'next/image'
import Link from 'next/link'
import { FiGithub } from 'react-icons/fi'
import painting from '@/assets/temeraire.webp'

interface HeaderProps {
    isCompact?: boolean
}

// Compact mode hides the subline, which keeps the result actions on the first screen.
export default function Header({ isCompact = false }: HeaderProps) {
    return (
        <header className="text-[rgb(var(--painting-ink))]">
            <div className="fixed inset-0 -z-10 overflow-hidden bg-[rgb(var(--painting-shadow))]">
                <Image
                    src={painting}
                    alt=""
                    fill
                    priority
                    unoptimized
                    sizes="100vw"
                    placeholder="blur"
                    className="animate-painting-in object-cover object-[50%_60%]"
                />
                <div className="painting-scrim absolute inset-0" />
            </div>

            <nav className="animate-rise-in mx-auto flex w-full max-w-[928px] items-center justify-between gap-4 px-5 pt-[clamp(14px,2.6vh,22px)] sm:px-6 [animation-delay:100ms]">
                <Link href="/" className="group flex items-center gap-3">
                    <svg aria-hidden viewBox="0 0 32 32" className="h-8 w-8 shrink-0">
                        <rect width="32" height="32" rx="8" fill="rgb(var(--painting-ink))" />
                        <rect x="7" y="11" width="18" height="3" rx="1.5" fill="rgb(17 18 15 / 0.35)" />
                        <rect x="7" y="18" width="8" height="3" rx="1.5" fill="#9a4f22" className="origin-left transition-transform duration-300 ease-out-expo group-hover:scale-x-[2.25]" />
                    </svg>
                    <span className="flex flex-col leading-tight">
                        <span className="text-[16px] font-semibold tracking-[-0.01em]">FileCompressor</span>
                        <span className="hidden text-[12px] text-[rgb(var(--painting-ink)/0.72)] sm:block">Fast & Secure Compression</span>
                    </span>
                </Link>
                <a
                    href="https://github.com/latreon/file-composer"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-2 rounded-full px-4 py-2 text-[14px] font-medium ring-1 ring-inset ring-[rgb(var(--painting-ink)/0.3)] transition-colors duration-150 hover:bg-[rgb(var(--painting-ink)/0.12)]"
                >
                    <FiGithub aria-hidden className="h-4 w-4" />
                    GitHub
                </a>
            </nav>

            <div className="mx-auto mt-[clamp(8px,2.6vh,48px)] w-full max-w-[1120px] px-5 text-center sm:px-8">
                <h1 className="text-balance text-[clamp(2.5rem,min(6.4vw,8.5vh),5.25rem)] font-medium leading-[0.98] tracking-[-0.03em]">
                    <span className="animate-rise-in block [animation-delay:250ms]">Compress</span>
                    <span className="animate-rise-in block text-[rgb(var(--painting-accent))] [animation-delay:360ms]">any file.</span>
                </h1>
                <p className={`animate-rise-in mx-auto mt-[clamp(10px,2vh,20px)] max-w-[34ch] ${isCompact ? 'hidden' : ''} text-[17px] leading-snug text-[rgb(var(--painting-ink)/0.86)] [animation-delay:480ms]`}>
                    Drop any file to compress it instantly
                </p>
            </div>
        </header>
    )
}
