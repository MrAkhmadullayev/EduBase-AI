'use client'

import { PanelLeft, Plus, Settings, Pencil, Trash2 } from 'lucide-react'
import Link from 'next/link'
import { useState, useRef, useEffect, type ReactNode } from 'react'

import { ChatInput } from '@/components/chat-input'
import { ChatSidebar } from '@/components/chat-sidebar'
import { Button } from '@/components/ui/button'
import { UserMenu } from '@/components/user-menu'
import { useSidebar } from '@/hooks/use-sidebar'
import { ChatProvider, useChatContext } from '@/lib/chat-context'
import { cn } from '@/lib/utils'

export default function ChatLayout({ children }: { children: ReactNode }) {
	return (
		<ChatProvider>
			<ChatLayoutInner>{children}</ChatLayoutInner>
		</ChatProvider>
	)
}

function ChatLayoutInner({ children }: { children: ReactNode }) {
	const { isOpen, isMobile, toggle, close } = useSidebar()
	const {
		chats,
		activeChatId,
		activeChat,
		messages,
		isStreaming,
		error,
		user,
		token,
		loading,
		sendMessage,
		stopStreaming,
		onNewChat,
		onDeleteChat,
		onUpdateTitle,
		selectChat,
		clearError,
		logout,
	} = useChatContext()

	const [editingTitle, setEditingTitle] = useState(false)
	const [titleValue, setTitleValue] = useState('')
	const titleInputRef = useRef<HTMLInputElement>(null)

	useEffect(() => {
		if (editingTitle && titleInputRef.current) {
			titleInputRef.current.focus()
		}
	}, [editingTitle])

	function startEditing() {
		if (!activeChat) return
		setEditingTitle(true)
		setTitleValue(activeChat.title || 'Yangi chat')
	}

	function commitEdit() {
		if (editingTitle && titleValue.trim() && activeChatId) {
			onUpdateTitle(activeChatId, titleValue.trim())
		}
		setEditingTitle(false)
	}

	if (loading || !token || !user) {
		return (
			<main className='grid min-h-dvh place-items-center bg-background'>
				<div className='flex flex-col items-center gap-3'>
					<div className='h-8 w-8 animate-spin rounded-full border-2 border-primary border-t-transparent' />
					<span className='text-sm text-muted-foreground'>Yuklanmoqda...</span>
				</div>
			</main>
		)
	}

	const sidebarContent = (
		<ChatSidebar
			chats={chats}
			activeChatId={activeChatId}
			onNewChat={() => {
				onNewChat()
				if (isMobile) close()
			}}
			onSelectChat={id => {
				selectChat(id)
				if (isMobile) close()
			}}
			onDeleteChat={onDeleteChat}
			onUpdateTitle={onUpdateTitle}
			onCloseSidebar={close}
		/>
	)

	return (
		<div className='flex h-dvh overflow-hidden bg-background text-foreground'>
			{/* Desktop sidebar */}
			{!isMobile && (
				<aside
					className={cn(
						'h-full shrink-0 overflow-hidden border-r border-sidebar-border bg-sidebar sidebar-transition',
						isOpen ? 'w-[260px]' : 'w-0 border-r-0',
					)}
				>
					<div className='h-full w-[260px]'>{sidebarContent}</div>
				</aside>
			)}

			{/* Mobile sidebar overlay */}
			{isMobile && isOpen && (
				<>
					<div
						className='fixed inset-0 z-40 bg-black/60 backdrop-blur-sm'
						onClick={close}
						role='presentation'
					/>
					<aside className='fixed left-0 top-0 z-50 h-full w-[280px] bg-sidebar shadow-2xl animate-slide-in-left'>
						{sidebarContent}
					</aside>
				</>
			)}

			{/* Main content */}
			<section className='flex min-w-0 flex-1 flex-col'>
				{/* Header */}
				<header className='flex h-12 shrink-0 items-center justify-between border-b border-border px-3'>
					<div className='flex min-w-0 items-center gap-1'>
						<Button
							type='button'
							variant='ghost'
							size='icon'
							className='h-8 w-8'
							onClick={toggle}
							aria-label='Toggle sidebar'
						>
							<PanelLeft className='h-4 w-4' />
						</Button>

						{!isOpen && !isMobile && (
							<Button
								type='button'
								variant='ghost'
								size='icon'
								className='h-8 w-8'
								onClick={onNewChat}
								aria-label='New chat'
							>
								<Plus className='h-4 w-4' />
							</Button>
						)}

						{activeChat && editingTitle ? (
							<form
								onSubmit={e => {
									e.preventDefault()
									commitEdit()
								}}
								className='flex items-center ml-1'
							>
								<input
									ref={titleInputRef}
									type='text'
									value={titleValue}
									onChange={e => setTitleValue(e.target.value)}
									onBlur={commitEdit}
									onKeyDown={e => {
										if (e.key === 'Escape') {
											setEditingTitle(false)
											setTitleValue('')
										}
									}}
									className='h-7 rounded-md bg-secondary/50 px-2 text-sm font-medium outline-none border border-border focus:border-primary w-[140px] sm:w-[200px]'
								/>
							</form>
						) : (
							<div className='ml-1 truncate text-sm font-medium'>
								{activeChat?.title ?? 'EduBase AI'}
							</div>
						)}
					</div>

					<div className='flex shrink-0 items-center gap-1 sm:gap-2'>
						{activeChat && !editingTitle && (
							<div className='flex items-center mr-0 sm:mr-1'>
								<Button
									type='button'
									variant='ghost'
									size='icon'
									className='h-8 w-8 text-muted-foreground hover:text-foreground'
									onClick={startEditing}
									aria-label='Tahrirlash'
								>
									<Pencil className='h-4 w-4' />
								</Button>
								<Button
									type='button'
									variant='ghost'
									size='icon'
									className='h-8 w-8 text-muted-foreground hover:text-destructive'
									onClick={() => {
										if (window.confirm("Chatni o'chirishni xohlaysizmi?")) {
											onDeleteChat(activeChatId!)
										}
									}}
									aria-label="O'chirish"
								>
									<Trash2 className='h-4 w-4' />
								</Button>
							</div>
						)}
						{user.role === 'Admin' && (
							<Button asChild variant='ghost' size='icon' className='h-8 w-8 text-muted-foreground hover:text-foreground' aria-label='Settings'>
								<Link href='/admin'>
									<Settings className='h-4 w-4' />
								</Link>
							</Button>
						)}
						<UserMenu user={user} onLogout={logout} />
					</div>
				</header>

				{/* Page content (messages or empty state) */}
				<div className='flex min-h-0 flex-1 flex-col overflow-hidden'>
					{children}
				</div>

				{/* Error bar */}
				{error && (
					<div className='mx-auto w-full max-w-3xl px-4'>
						<div className='mb-2 flex items-center justify-between rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive'>
							<span>{error}</span>
							<button
								type='button'
								onClick={clearError}
								className='ml-2 text-xs underline'
							>
								Yopish
							</button>
						</div>
					</div>
				)}

				{/* Chat input */}
				<ChatInput
					onSubmit={sendMessage}
					isStreaming={isStreaming}
					onStop={stopStreaming}
				/>
			</section>
		</div>
	)
}
