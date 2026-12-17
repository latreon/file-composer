import { useCallback, useState } from 'react'
import { FileRejection, useDropzone } from 'react-dropzone'
import { FiUpload } from 'react-icons/fi'
import { formatBytes } from '@/utils/formatBytes'

const maxUploadSize = 100 * 1024 * 1024

const requiredExtensions: Record<string, string[]> = {
    pdf: ['.pdf'],
    png: ['.png'],
    jpg: ['.jpg', '.jpeg'],
}

const acceptedTypes: Record<string, Record<string, string[]>> = {
    pdf: { 'application/pdf': ['.pdf'] },
    png: { 'image/png': ['.png'] },
    jpg: { 'image/jpeg': ['.jpg', '.jpeg'] },
}

interface FileUploadProps {
    onFileSelect: (file: File) => void
    isLoading: boolean
    format: string
    uploadingFile: File | null
    uploadProgress: number
}

export default function FileUpload({ onFileSelect, isLoading, format, uploadingFile, uploadProgress }: FileUploadProps) {
    const [errorMessage, setErrorMessage] = useState<string | null>(null)

    const onDrop = useCallback(
        (acceptedFiles: File[], fileRejections: FileRejection[]) => {
            const rejectedFile = fileRejections[0]?.file
            if (rejectedFile && rejectedFile.size > maxUploadSize) {
                setErrorMessage(`${rejectedFile.name} is ${formatBytes(rejectedFile.size)}. The limit is 100 MB.`)
                return
            }

            const file = acceptedFiles[0] ?? rejectedFile
            if (!file) {
                return
            }

            const extensions = requiredExtensions[format]
            if (extensions && !extensions.some((extension) => file.name.toLowerCase().endsWith(extension))) {
                setErrorMessage(`${format.toUpperCase()} compression needs a ${extensions.join(' or ')} file. Pick another file or switch to Auto.`)
                return
            }

            setErrorMessage(null)
            onFileSelect(file)
        },
        [onFileSelect, format]
    )

    const { getRootProps, getInputProps, isDragActive, open } = useDropzone({
        onDrop,
        disabled: isLoading,
        multiple: false,
        maxSize: maxUploadSize,
        noClick: true,
        accept: acceptedTypes[format],
    })

    if (isLoading && uploadingFile) {
        const isUploading = uploadProgress < 1

        return (
            <div className="rounded-lg bg-paper/70 px-6 py-10 ring-1 ring-inset ring-line/10 sm:px-10" aria-live="polite">
                <div className="flex items-baseline justify-between gap-4">
                    <p className="truncate text-[16px] font-medium">{uploadingFile.name}</p>
                    <p className="shrink-0 font-mono text-[13px] tabular-nums text-muted">{formatBytes(uploadingFile.size)}</p>
                </div>
                <div className="relative mt-5 h-[3px] overflow-hidden rounded-full bg-line/10">
                    {isUploading ? (
                        <div
                            className="h-full origin-left rounded-full bg-accent transition-transform duration-200 ease-out"
                            style={{ transform: `scaleX(${uploadProgress})` }}
                        />
                    ) : (
                        <div className="animate-compressing-sweep h-full w-2/5 rounded-full bg-accent" />
                    )}
                </div>
                <p className="mt-3 text-[14px] text-muted">
                    {isUploading
                        ? `Uploading ${Math.round(uploadProgress * 100)}%`
                        : format === 'pdf' ? 'Optimizing PDF…' : 'Compressing your file…'}
                </p>
            </div>
        )
    }

    return (
        <div>
            {errorMessage && (
                <p role="alert" className="mb-3 rounded-lg bg-danger/10 px-4 py-3 text-[14px] text-danger">
                    {errorMessage}
                </p>
            )}
            <div
                {...getRootProps()}
                className={`group flex flex-col items-center rounded-lg border-[1.5px] border-dashed px-6 py-[clamp(18px,3.4vh,40px)] text-center transition-[background-color,border-color] duration-200 ${isDragActive
                    ? 'border-accent bg-accent/[0.07]'
                    : 'border-line/20 bg-paper/50 hover:border-line/35'
                    }`}
            >
                <input {...getInputProps()} />
                <FiUpload
                    aria-hidden
                    className={`h-7 w-7 stroke-[1.5] transition-transform duration-300 ease-out-expo ${isDragActive ? '-translate-y-1 text-accent' : 'text-muted'}`}
                />
                <p className="mt-[clamp(10px,1.6vh,16px)] text-[20px] font-medium tracking-[-0.01em]">
                    {isDragActive ? 'Release to compress' : 'Drag & drop your file here'}
                </p>
                <button type="button" onClick={open} className="button-primary mt-[clamp(12px,2vh,20px)]">
                    Choose a file
                </button>
                <p className="mt-[clamp(12px,2vh,20px)] text-[13px] text-muted">
                    {requiredExtensions[format] ? `${format.toUpperCase()} files only` : 'Any file type supported'} · Max size: 100 MB ·{' '}
                    {format ? `Will be compressed as .${format}` : 'Keeps its original format'}
                </p>
            </div>
        </div>
    )
}
