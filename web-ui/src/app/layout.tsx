import './globals.css'
import type { Metadata, Viewport } from 'next'
import { Schibsted_Grotesk, Spline_Sans_Mono } from 'next/font/google'

const sans = Schibsted_Grotesk({ subsets: ['latin'], variable: '--font-sans', display: 'swap' })
const mono = Spline_Sans_Mono({ subsets: ['latin'], variable: '--font-mono', display: 'swap' })

export const metadata: Metadata = {
    title: 'File Compressor',
    description: 'Compress any file with drag and drop ease',
}

export const viewport: Viewport = {
    themeColor: [
        { media: '(prefers-color-scheme: light)', color: '#f2f0e8' },
        { media: '(prefers-color-scheme: dark)', color: '#11120f' },
    ],
}

export default function RootLayout({
    children,
}: {
    children: React.ReactNode
}) {
    return (
        <html lang="en" className={`${sans.variable} ${mono.variable}`}>
            <body className="min-h-screen font-sans">
                {children}
            </body>
        </html>
    )
}
