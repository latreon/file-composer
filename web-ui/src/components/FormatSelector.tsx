import { useEffect, useState } from 'react'

interface FormatSelectorProps {
    selected: string
    onSelect: (format: string) => void
    disabled?: boolean
}

interface FormatDetails {
    name: string
    description: string
}

// JPEG is the same format as JPG. The page sends "jpeg" when the file name ends in .jpeg.
const formatOrder = ['', 'zip', 'tar.zst', 'pdf', 'png', 'jpg']

const formatInfo: Record<string, FormatDetails> = {
    '': {
        name: 'Auto',
        description: 'Maintain original file format (e.g., PDF stays as PDF)',
    },
    zip: {
        name: 'ZIP',
        description: 'Good balance of compression ratio and compatibility',
    },
    'tar.zst': {
        name: 'TAR.ZST',
        description: 'Smallest files, needs the zstd tool to open',
    },
    pdf: {
        name: 'PDF',
        description: 'Lossless PDF compression while maintaining quality',
    },
    png: {
        name: 'PNG',
        description: 'Smaller PNG image. Large images are scaled down.',
    },
    jpg: {
        name: 'JPG',
        description: 'Much smaller JPG image. Lowers quality and scales large images down.',
    },
}

export default function FormatSelector({ selected, onSelect, disabled = false }: FormatSelectorProps) {
    const [formatIds, setFormatIds] = useState<string[]>(formatOrder)

    useEffect(() => {
        const fetchFormats = async () => {
            try {
                const response = await fetch('/api/formats')
                const data: { formats: string[] } = await response.json()
                setFormatIds(formatOrder.filter((formatId) => formatId === '' || data.formats.includes(formatId)))
            } catch (error) {
                console.error('Error fetching formats:', error)
            }
        }

        fetchFormats()
    }, [])

    return (
        <fieldset disabled={disabled} className="min-w-0">
            <legend className="mb-3 text-[13px] font-medium text-muted">Format</legend>
            <div className="flex flex-wrap gap-1.5">
                {formatIds.map((formatId) => (
                    <label key={formatId || 'auto'} className="relative">
                        <input
                            type="radio"
                            name="format"
                            value={formatId}
                            checked={selected === formatId}
                            onChange={() => onSelect(formatId)}
                            className="peer sr-only"
                        />
                        <span className="block cursor-pointer select-none rounded-full px-4 py-2 text-[14px] font-medium text-muted ring-1 ring-inset ring-line/15 transition-[background-color,color,box-shadow] duration-150 hover:text-ink hover:ring-accent/40 peer-checked:bg-accent/[0.12] peer-checked:text-accent peer-checked:ring-accent/50 peer-focus-visible:outline peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent peer-disabled:cursor-not-allowed peer-disabled:opacity-50">
                            {formatInfo[formatId]?.name ?? formatId.toUpperCase()}
                        </span>
                    </label>
                ))}
            </div>
            <p aria-live="polite" className="mt-3 min-h-[1.5em] text-[14px] text-muted">
                {formatInfo[selected]?.description}
            </p>
        </fieldset>
    )
}
