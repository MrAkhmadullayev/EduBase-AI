'use client'

import { ArrowUp, Square, X } from 'lucide-react'
import { FormEvent, useRef, useState } from 'react'

import FileUploadButton, { type FileData } from '@/components/file-upload'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'

export function ChatInput({
	onSubmit,
	isStreaming,
	onStop,
}: {
	onSubmit: (content: string, file?: FileData | null) => Promise<void>
	isStreaming: boolean
	onStop: () => void
}) {
	const [draft, setDraft] = useState('')
	const [selectedFile, setSelectedFile] = useState<FileData | null>(null)
	const [isUploading, setIsUploading] = useState(false)
	const textareaRef = useRef<HTMLTextAreaElement>(null)

	const handleSubmit = (e?: FormEvent) => {
		e?.preventDefault()
		if (isStreaming || isUploading) return
		const text = draft.trim()
		if (!text && !selectedFile) return

		onSubmit(text, selectedFile)
		setDraft('')
		setSelectedFile(null)
		
		// Reset textarea height
		if (textareaRef.current) {
			textareaRef.current.style.height = '52px'
		}
	}

	const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault()
			handleSubmit()
		}
	}

	const handleInput = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
		setDraft(e.target.value)
		// Auto-resize
		const target = e.target
		target.style.height = '52px'
		target.style.height = `${Math.min(target.scrollHeight, 200)}px`
	}

	return (
		<div className="mx-auto w-full max-w-3xl shrink-0 px-4 pb-6 pt-2">
			<div className="relative flex flex-col rounded-2xl border border-input bg-background shadow-sm transition-shadow focus-within:ring-1 focus-within:ring-ring">
				{/* File Chip */}
				{selectedFile && (
					<div className="px-3 pt-3 pb-1">
						<div className="inline-flex items-center gap-2 rounded-lg border bg-secondary/50 px-2 py-1.5 text-sm">
							<div className="relative h-8 w-8 shrink-0 overflow-hidden rounded bg-background border flex items-center justify-center">
								{selectedFile.thumbnailUrl ? (
									<img src={selectedFile.thumbnailUrl} alt="preview" className="h-full w-full object-cover" />
								) : (
									<span className="text-xs font-semibold">{selectedFile.file.name.split('.').pop()?.toUpperCase()}</span>
								)}
							</div>
							<div className="flex flex-col">
								<span className="max-w-[150px] truncate font-medium text-xs">{selectedFile.file.name}</span>
								<span className="text-[10px] text-muted-foreground">{(selectedFile.file.size / 1024 / 1024).toFixed(2)} MB</span>
							</div>
							<button
								type="button"
								onClick={() => setSelectedFile(null)}
								className="ml-1 rounded-full p-1 hover:bg-muted-foreground/20 text-muted-foreground hover:text-foreground transition-colors"
							>
								<X className="h-3.5 w-3.5" />
							</button>
						</div>
					</div>
				)}

				<form onSubmit={handleSubmit} className="flex flex-col w-full relative">
					<Textarea
						ref={textareaRef}
						value={draft}
						onChange={handleInput}
						onKeyDown={handleKeyDown}
						placeholder="Xabar yozing..."
						className="min-h-[52px] max-h-[200px] w-full resize-none border-0 bg-transparent px-4 py-3.5 shadow-none focus-visible:ring-0 text-[15px]"
						disabled={isStreaming}
						rows={1}
					/>
					
					<div className="flex items-center justify-between px-3 pb-3">
						<FileUploadButton
							onFileSelect={setSelectedFile}
							onUploadingChange={setIsUploading}
							disabled={isStreaming || isUploading}
						/>

						{isStreaming ? (
							<Button
								type="button"
								size="icon"
								variant="default"
								className="h-8 w-8 rounded-full bg-foreground text-background hover:bg-foreground/90 transition-transform active:scale-95"
								onClick={onStop}
							>
								<Square className="h-3.5 w-3.5 fill-current" />
							</Button>
						) : (
							<Button
								type="submit"
								size="icon"
								disabled={(!draft.trim() && !selectedFile) || isUploading}
								className="h-8 w-8 rounded-full bg-foreground text-background hover:bg-foreground/90 transition-all active:scale-95 disabled:opacity-50 disabled:bg-muted disabled:text-muted-foreground"
							>
								<ArrowUp className="h-4 w-4" />
							</Button>
						)}
					</div>
				</form>
			</div>
			<div className="text-center mt-2">
				<span className="text-[11px] text-muted-foreground">EduBase AI xatolar qilishi mumkin. Muhim ma'lumotlarni tekshirib ko'ring.</span>
			</div>
		</div>
	)
}
