'use client'

import { Check, Copy, ArrowDown } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import ReactMarkdown from 'react-markdown'
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter'
import { oneDark } from 'react-syntax-highlighter/dist/esm/styles/prism'
import remarkGfm from 'remark-gfm'

import { ScrollArea } from '@/components/ui/scroll-area'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import type { ChatMessage } from '@/types/api'

export function MessageList({
	messages,
	isStreaming,
}: {
	messages: ChatMessage[]
	isStreaming: boolean
}) {
	const bottomRef = useRef<HTMLDivElement | null>(null)
	const viewportRef = useRef<HTMLDivElement | null>(null)
	const [isScrolledUp, setIsScrolledUp] = useState(false)

	const handleScroll = (e: React.UIEvent<HTMLDivElement>) => {
		const target = e.currentTarget
		// Allow a small threshold (e.g. 50px) to consider "at bottom"
		const isUp = target.scrollHeight - target.scrollTop - target.clientHeight > 50
		setIsScrolledUp(isUp)
	}

	const scrollToBottom = () => {
		setIsScrolledUp(false)
		bottomRef.current?.scrollIntoView({ behavior: 'smooth', block: 'end' })
	}

	useEffect(() => {
		if (!isScrolledUp) {
			bottomRef.current?.scrollIntoView({ behavior: 'auto', block: 'end' })
		}
	}, [messages, isScrolledUp])

	if (messages.length === 0) {
		return (
			<div className="flex min-h-0 flex-1 items-center justify-center px-4">
				<div className="text-center animate-fade-in">
					<h1 className="text-3xl font-bold tracking-tight mb-2 bg-gradient-to-r from-indigo-500 to-purple-500 bg-clip-text text-transparent">
						EduBase AI
					</h1>
					<p className="text-muted-foreground text-sm">AI yordamchingizga xush kelibsiz</p>
				</div>
			</div>
		)
	}

	return (
		<div className="relative flex-1 min-h-0 flex flex-col">
			<ScrollArea 
				className="flex-1 min-h-0 chat-scrollbar"
				viewportRef={viewportRef}
				onScroll={handleScroll}
			>
				<div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8">
					{messages.map(message => (
						<MessageItem 
							key={message.id} 
							message={message} 
							isStreaming={message.status === 'generating'} 
						/>
					))}
					<div ref={bottomRef} className="h-4" />
				</div>
			</ScrollArea>

			{isScrolledUp && (
				<Button
					type="button"
					variant="outline"
					size="icon"
					className="absolute bottom-6 right-6 h-8 w-8 rounded-full shadow-md z-10 animate-fade-in bg-background/80 backdrop-blur-sm hover:bg-accent"
					onClick={scrollToBottom}
					aria-label="Pastga tushish"
				>
					<ArrowDown className="h-4 w-4" />
				</Button>
			)}
		</div>
	)
}

function MessageItem({ message, isStreaming }: { message: ChatMessage, isStreaming: boolean }) {
	const [copied, setCopied] = useState(false)
	const isUser = message.role === 'user'

	async function onCopy() {
		try {
			await navigator.clipboard.writeText(message.content)
			setCopied(true)
			setTimeout(() => setCopied(false), 2000)
		} catch (e) {
			// fallback if needed
		}
	}

	return (
		<article
			className={cn(
				'group flex w-full relative',
				isUser ? 'justify-end' : 'justify-start'
			)}
		>
			<div
				className={cn(
					'max-w-[85%] break-words text-sm leading-7 relative',
					isUser
						? 'rounded-2xl bg-user-bubble text-user-bubble-foreground px-5 py-2.5 whitespace-pre-wrap shadow-sm'
						: 'px-1 py-1'
				)}
				style={{ overflowWrap: 'anywhere' }}
			>
				{message.attachments && message.attachments.length > 0 && (
					<div className="flex flex-wrap gap-2 mb-3">
						{message.attachments.map((att, i) => (
							att.type === 'image' ? (
								<img 
									key={i} 
									src={att.bytescaleUrl} 
									alt={att.fileName} 
									className="max-w-[250px] max-h-[250px] rounded-lg object-cover border border-white/20" 
								/>
							) : (
								<div key={i} className="flex items-center gap-2 rounded bg-black/10 dark:bg-white/10 px-3 py-1.5 text-xs border border-white/10">
									<span className="truncate max-w-[200px] font-medium">{att.fileName}</span>
								</div>
							)
						))}
					</div>
				)}

				{isUser ? (
					message.content
				) : (
					<MarkdownContent content={message.content} isStreaming={isStreaming} />
				)}

				{message.status === 'failed' && (
					<div className="mt-2 text-xs text-destructive font-medium">Xatolik yuz berdi</div>
				)}

				{/* Copy Button */}
				{!isStreaming && (
					<div className={cn(
						"absolute opacity-0 group-hover:opacity-100 transition-opacity",
						isUser ? "-bottom-6 right-2" : "-bottom-6 left-0"
					)}>
						<button
							onClick={onCopy}
							className="flex items-center gap-1.5 rounded-md p-1 hover:bg-secondary text-muted-foreground hover:text-foreground text-xs"
							title="Nusxa olish"
						>
							{copied ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
							{copied && <span>Nusxa olindi!</span>}
						</button>
					</div>
				)}
			</div>
		</article>
	)
}

export function MarkdownContent({
	content,
	isStreaming,
}: {
	content: string
	isStreaming: boolean
}) {
	if (!content && isStreaming) {
		return (
			<div className="flex h-6 items-center">
				<span className="inline-block h-3 w-3 animate-pulse rounded-full bg-foreground/40" />
			</div>
		)
	}

	return (
		<div className="prose prose-sm prose-neutral dark:prose-invert max-w-none prose-p:leading-relaxed prose-pre:p-0">
			<ReactMarkdown
				remarkPlugins={[remarkGfm]}
				components={{
					code({ className, children, ...props }) {
						const match = /language-(\w+)/.exec(className || '')
						const codeString = String(children).replace(/\n$/, '')

						if (match) {
							return <CodeBlock language={match[1]} code={codeString} />
						}

						return (
							<code
								className="rounded bg-secondary px-1.5 py-0.5 text-[13px] font-mono text-secondary-foreground"
								{...props}
							>
								{children}
							</code>
						)
					},
					pre({ children }) {
						return <>{children}</>
					},
					table({ children }) {
						return (
							<div className="my-4 overflow-x-auto rounded-lg border border-border">
								<table className="min-w-full text-sm m-0">{children}</table>
							</div>
						)
					},
					th({ children }) {
						return (
							<th className="border-b border-border bg-secondary/50 px-4 py-2.5 text-left text-xs font-semibold uppercase tracking-wider text-muted-foreground m-0">
								{children}
							</th>
						)
					},
					td({ children }) {
						return <td className="border-b border-border px-4 py-2.5 text-sm m-0">{children}</td>
					},
					a({ href, children }) {
						return (
							<a
								href={href}
								target="_blank"
								rel="noopener noreferrer"
								className="text-primary underline underline-offset-4 hover:text-primary/80 transition-colors font-medium"
							>
								{children}
							</a>
						)
					},
					ul({ children }) {
						return <ul className="my-3 list-disc space-y-1.5 pl-6 marker:text-muted-foreground">{children}</ul>
					},
					ol({ children }) {
						return <ol className="my-3 list-decimal space-y-1.5 pl-6 marker:text-muted-foreground">{children}</ol>
					},
					li({ children }) {
						return <li className="leading-relaxed">{children}</li>
					},
					h1({ children }) {
						return <h1 className="mt-6 mb-4 text-2xl font-bold tracking-tight">{children}</h1>
					},
					h2({ children }) {
						return <h2 className="mt-6 mb-3 text-xl font-semibold tracking-tight">{children}</h2>
					},
					h3({ children }) {
						return <h3 className="mt-5 mb-2 text-lg font-medium">{children}</h3>
					},
					blockquote({ children }) {
						return (
							<blockquote className="my-4 border-l-4 border-primary/30 bg-primary/5 px-4 py-1.5 italic text-muted-foreground rounded-r-lg">
								{children}
							</blockquote>
						)
					},
					hr() {
						return <hr className="my-6 border-border" />
					},
					p({ children }) {
						return <p className="my-3 leading-relaxed">{children}</p>
					},
				}}
			>
				{content}
			</ReactMarkdown>
		</div>
	)
}

function CodeBlock({ language, code }: { language: string; code: string }) {
	const [copied, setCopied] = useState(false)

	async function onCopy() {
		try {
			await navigator.clipboard.writeText(code)
			setCopied(true)
			setTimeout(() => setCopied(false), 2000)
		} catch {
			// ignore
		}
	}

	return (
		<div className="group/code relative my-4 overflow-hidden rounded-xl border border-border/50 bg-[#282c34] shadow-sm">
			<div className="flex items-center justify-between border-b border-white/10 bg-white/5 px-4 py-2">
				<span className="text-xs font-medium text-white/70">{language}</span>
				<button
					type="button"
					onClick={onCopy}
					className="flex items-center gap-1.5 text-xs text-white/50 transition-colors hover:text-white/90"
					title="Nusxa olish"
				>
					{copied ? (
						<>
							<Check className="h-3.5 w-3.5" />
							<span>Nusxa olindi!</span>
						</>
					) : (
						<>
							<Copy className="h-3.5 w-3.5" />
							<span>Nusxa olish</span>
						</>
					)}
				</button>
			</div>
			<div className="overflow-x-auto text-[13px] leading-relaxed">
				<SyntaxHighlighter
					style={oneDark}
					language={language}
					PreTag="div"
					customStyle={{
						margin: 0,
						padding: '1rem',
						background: 'transparent',
						fontSize: '13px',
						lineHeight: '1.6',
					}}
					codeTagProps={{
						style: {
							fontFamily: "ui-monospace, SFMono-Regular, 'SF Mono', Menlo, Monaco, Consolas, monospace",
						},
					}}
				>
					{code}
				</SyntaxHighlighter>
			</div>
		</div>
	)
}
