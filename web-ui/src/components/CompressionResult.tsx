import { useEffect, useState } from 'react'
import { FiAlertCircle, FiArrowDown, FiCheck, FiRefreshCw } from 'react-icons/fi'
import { formatBytes } from '@/utils/formatBytes'

interface CompressionResultProps {
    result: {
        success: boolean
        message?: string
        downloadLink?: string
        outputSize?: number
        inputSize?: number
    }
    fileName?: string
    format?: string
    onReset: () => void
}

const counterDuration = 1200

// Counts from 0 to the target once, easing out. Reduced motion shows the final value at once.
function useCountUp(target: number) {
    const [value, setValue] = useState(0)

    useEffect(() => {
        if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            setValue(target)
            return
        }
        let frame = 0
        const start = performance.now()
        const tick = (now: number) => {
            const progress = Math.min((now - start) / counterDuration, 1)
            setValue(target * (1 - Math.pow(2, -10 * progress)))
            if (progress < 1) frame = requestAnimationFrame(tick)
            else setValue(target)
        }
        frame = requestAnimationFrame(tick)
        return () => cancelAnimationFrame(frame)
    }, [target])

    return value
}

export default function CompressionResult({ result, fileName, format, onReset }: CompressionResultProps) {
    const inputSize = result.inputSize ?? 0
    const outputSize = result.outputSize ?? 0
    const savedBytes = Math.max(inputSize - outputSize, 0)
    const sizeRatio = inputSize > 0 ? Math.min(outputSize / inputSize, 1) : 1
    const savedPercent = inputSize > 0 ? (savedBytes / inputSize) * 100 : 0
    const countedBytes = useCountUp(savedBytes)
    const shrinkingSize = inputSize - countedBytes
    const [isDrawn, setIsDrawn] = useState(false)

    useEffect(() => {
        const frame = requestAnimationFrame(() => setIsDrawn(true))
        return () => cancelAnimationFrame(frame)
    }, [])

    if (!result.success) {
        return (
            <div className="px-1 py-6 text-center" role="alert">
                <FiAlertCircle aria-hidden className="mx-auto h-7 w-7 stroke-[1.5] text-danger" />
                <h2 className="mt-4 text-[24px] font-medium tracking-[-0.02em]">
                    {format === 'pdf' ? 'PDF optimization failed' : 'Compression failed'}
                </h2>
                <p className="mx-auto mt-2 max-w-[52ch] text-[15px] text-muted">{result.message}</p>
                <button onClick={onReset} className="button-primary mt-6">
                    <FiRefreshCw aria-hidden />
                    Try again
                </button>
            </div>
        )
    }

    return (
        <div>
            <div className="flex items-center gap-3">
                <span className="grid h-8 w-8 place-items-center rounded-full bg-accent/15 text-accent">
                    <FiCheck aria-hidden className="h-4 w-4 stroke-[2.5]" />
                </span>
                <h2 className="text-[22px] font-medium tracking-[-0.02em]">
                    {format === 'pdf' ? 'PDF optimized' : 'Compression complete'}
                </h2>
            </div>

            <dl className="mt-[clamp(14px,2.6vh,28px)] divide-y divide-line/10 border-y border-line/10 text-[15px]">
                {fileName && (
                    <div className="grid grid-cols-[7rem_1fr] items-baseline gap-4 py-[clamp(8px,1.5vh,14px)]">
                        <dt className="text-muted">File</dt>
                        <dd className="truncate">{fileName}</dd>
                    </div>
                )}
                <div className="grid grid-cols-[7rem_1fr] items-baseline gap-4 py-[clamp(8px,1.5vh,14px)]">
                    <dt className="text-muted">Before</dt>
                    <dd className="font-mono tabular-nums text-muted line-through decoration-line/40">{formatBytes(inputSize)}</dd>
                </div>
                <div className="grid grid-cols-[7rem_1fr] items-baseline gap-4 py-[clamp(8px,1.5vh,14px)]">
                    <dt className="text-muted">After</dt>
                    <dd className="font-mono text-[22px] font-medium tabular-nums text-accent">{formatBytes(shrinkingSize)}</dd>
                </div>
                <div className="grid grid-cols-[7rem_1fr] items-baseline gap-4 py-[clamp(8px,1.5vh,14px)]">
                    <dt className="text-muted">Saved</dt>
                    <dd className="font-mono tabular-nums">
                        {savedBytes > 0 ? (
                            <span className="flex flex-wrap gap-x-3">
                                <span>{formatBytes(countedBytes)}</span>
                                <span className="text-muted">{savedPercent.toFixed(1)}% smaller</span>
                            </span>
                        ) : (
                            'No saving. This file was already compressed.'
                        )}
                    </dd>
                </div>
            </dl>

            <div className="mt-[clamp(14px,2.6vh,28px)]" aria-hidden>
                <div className="relative h-2 overflow-hidden rounded-full bg-line/15">
                    <div
                        className="absolute inset-y-0 left-0 min-w-2 rounded-full bg-accent transition-[width] delay-150 duration-[1200ms] ease-out-expo"
                        style={{ width: `${(isDrawn ? sizeRatio : 1) * 100}%` }}
                    />
                </div>
                <p className="mt-2 font-mono text-[12px] tabular-nums text-muted">
                    {formatBytes(outputSize)} of {formatBytes(inputSize)}
                </p>
            </div>

            <div className="mt-[clamp(14px,2.8vh,32px)] flex flex-col gap-1 sm:flex-row sm:items-center sm:gap-2">
                <a href={result.downloadLink} className="button-primary" download>
                    <FiArrowDown aria-hidden />
                    {format === 'pdf' ? 'Download optimized PDF' : 'Download compressed file'}
                </a>
                <button onClick={onReset} className="button-quiet">
                    Compress another file
                </button>
            </div>
        </div>
    )
}
