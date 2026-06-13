'use client'

import { Loader2, Paperclip } from 'lucide-react'
import { useCallback, useRef } from 'react'

import { Button } from '@/components/ui/button'
import { getStoredToken } from '@/lib/auth'
import { API_BASE_URL } from '@/lib/config'

export interface FileData {
	file: File
	url?: string
	thumbnailUrl?: string
	analysis?: string
}

interface FileUploadButtonProps {
	onFileSelect: (file: FileData | null) => void
	onUploadingChange: (uploading: boolean) => void
	disabled?: boolean
}

export default function FileUploadButton({
	onFileSelect,
	onUploadingChange,
	disabled = false,
}: FileUploadButtonProps) {
	const fileInputRef = useRef<HTMLInputElement>(null)

	const processFile = useCallback(
		async (file: File) => {
			onUploadingChange(true)

			try {
				const formData = new FormData()
				formData.append('file', file)

				const token = getStoredToken()
				const headers: HeadersInit = {}
				if (token) {
					headers['Authorization'] = `Bearer ${token}`
				}

				// Upload file
				const response = await fetch(`${API_BASE_URL}/files/upload`, {
					method: 'POST',
					body: formData,
					headers,
				})

				if (!response.ok) {
					throw new Error('Upload failed')
				}

				const uploadedData = await response.json()

				const fileData: FileData = {
					file,
					url: uploadedData.fileUrl,
					thumbnailUrl: uploadedData.thumbnailUrl,
				}

				onFileSelect(fileData)
			} catch (error) {
				console.error('File upload error:', error)
				// Gracefully handle failure by resetting
				onFileSelect(null)
			} finally {
				onUploadingChange(false)
			}
		},
		[onFileSelect, onUploadingChange],
	)

	const handleFileInput = useCallback(
		(e: React.ChangeEvent<HTMLInputElement>) => {
			if (e.target.files && e.target.files.length > 0) {
				processFile(e.target.files[0])
			}
			// Reset input so same file can be selected again if needed
			if (fileInputRef.current) {
				fileInputRef.current.value = ''
			}
		},
		[processFile],
	)

	return (
		<>
			<input
				ref={fileInputRef}
				type="file"
				onChange={handleFileInput}
				className="hidden"
				disabled={disabled}
				accept="image/*,.pdf,.doc,.docx,.txt,.json,.csv,.xlsx"
			/>
			<Button
				type="button"
				variant="ghost"
				size="icon"
				className="h-8 w-8 rounded-full text-muted-foreground hover:text-foreground hover:bg-secondary/80 transition-colors"
				disabled={disabled}
				onClick={() => fileInputRef.current?.click()}
				title="Fayl yuklash"
			>
				{disabled && !fileInputRef.current?.files?.length ? (
					<Loader2 className="h-4 w-4 animate-spin" />
				) : (
					<Paperclip className="h-4 w-4" />
				)}
			</Button>
		</>
	)
}
