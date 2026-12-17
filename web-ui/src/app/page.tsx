'use client'

import { useState } from 'react'
import FileUpload from '@/components/FileUpload'
import CompressionResult from '@/components/CompressionResult'
import FormatSelector from '@/components/FormatSelector'
import Header from '@/components/Header'
import Footer from '@/components/Footer'

// Response type for the compression API
interface CompressionResponse {
    success: boolean
    message?: string
    downloadLink?: string
    outputSize?: number
    inputSize?: number
}

export default function Home() {
    const [format, setFormat] = useState<string>('')
    const [isLoading, setIsLoading] = useState<boolean>(false)
    const [result, setResult] = useState<CompressionResponse | null>(null)
    const [uploadingFile, setUploadingFile] = useState<File | null>(null)
    const [uploadProgress, setUploadProgress] = useState<number>(0)

    // Uses XMLHttpRequest because fetch does not report upload progress.
    const handleCompression = (file: File) => {
        setUploadingFile(file)
        setUploadProgress(0)
        setIsLoading(true)
        setResult(null)

        const formData = new FormData()
        formData.append('file', file)

        // The API checks that the format matches the file extension.
        const requestFormat = format === 'jpg' && file.name.toLowerCase().endsWith('.jpeg') ? 'jpeg' : format
        if (requestFormat) {
            formData.append('format', requestFormat)
        }

        const request = new XMLHttpRequest()
        request.open('POST', '/api/compress')
        request.upload.onprogress = (event) => {
            if (event.lengthComputable) {
                setUploadProgress(event.loaded / event.total)
            }
        }
        request.onload = () => {
            try {
                setResult(JSON.parse(request.responseText))
            } catch {
                setResult({ success: false, message: 'The server sent an answer the page could not read. Try again.' })
            }
            setIsLoading(false)
        }
        request.onerror = () => {
            console.error('Error compressing file: network error')
            setResult({
                success: false,
                message: 'Could not reach the compression server. Check that it is running, then try again.',
            })
            setIsLoading(false)
        }
        request.send(formData)
    }

    return (
        <main className="flex min-h-[100dvh] flex-col">
            <a href="#upload" className="sr-only z-50 rounded-full bg-ink text-[14px] text-paper focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:whitespace-nowrap focus:px-4 focus:py-3">
                Skip to file upload
            </a>
            <Header isCompact={result !== null} />

            <section id="upload" className="flex flex-1 items-center px-4 py-[clamp(12px,3vh,36px)] sm:px-6">
                <div className="tool-panel animate-rise-in mx-auto w-full max-w-[880px] rounded-[14px] bg-surface p-5 [animation-delay:560ms] sm:p-[clamp(20px,3.5vh,32px)]">
                    {result ? (
                        <CompressionResult
                            result={result}
                            fileName={uploadingFile?.name}
                            format={format}
                            onReset={() => setResult(null)}
                        />
                    ) : (
                        <div className="space-y-[clamp(16px,2.6vh,24px)]">
                            <FormatSelector
                                selected={format}
                                onSelect={setFormat}
                                disabled={isLoading}
                            />
                            <FileUpload
                                onFileSelect={handleCompression}
                                isLoading={isLoading}
                                format={format}
                                uploadingFile={uploadingFile}
                                uploadProgress={uploadProgress}
                            />
                        </div>
                    )}
                </div>
            </section>

            <Footer />
        </main>
    )
}
