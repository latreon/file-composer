export default function Footer() {
    return (
        <footer className="mx-auto w-full max-w-[928px] px-5 pb-[clamp(10px,2.2vh,24px)] sm:px-6">
            <div className="flex flex-col items-center gap-1 border-t border-[rgb(var(--painting-ink)/0.18)] pt-[clamp(10px,1.8vh,16px)] text-[13px] text-[rgb(var(--painting-ink)/0.78)] sm:flex-row sm:justify-between">
                <p>&copy; {new Date().getFullYear()} File Compressor</p>
                <p>Built with Go and Next.js</p>
            </div>
        </footer>
    )
}
