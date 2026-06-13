'use client'

import {
	Loader2,
	MessageSquare,
	Moon,
	Plus,
	Search,
	Sun,
	X,
} from 'lucide-react'
import { useMemo, useState } from 'react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Separator } from '@/components/ui/separator'
import { useTheme } from '@/hooks/use-theme'
import { cn } from '@/lib/utils'
import type { ChatSession } from '@/types/api'

interface ChatSidebarProps {
	chats: ChatSession[]
	activeChatId: string | null
	onNewChat: () => void
	onSelectChat: (id: string) => void
	onDeleteChat: (id: string) => Promise<void> // <-- SHU QATORNI QO'SHING
	onUpdateTitle: (id: string, title: string) => Promise<void> // <-- SHU HAM
	onCloseSidebar: () => void
}

export function ChatSidebar({
	chats,
	activeChatId,
	onNewChat,
	onSelectChat,
	onCloseSidebar,
}: ChatSidebarProps) {
	const [searchQuery, setSearchQuery] = useState('')
	const { theme, toggleTheme } = useTheme()

	const filteredChats = useMemo(() => {
		if (!searchQuery.trim()) return chats
		const q = searchQuery.toLowerCase()
		return chats.filter(chat =>
			(chat.title || 'Yangi chat').toLowerCase().includes(q),
		)
	}, [chats, searchQuery])

	return (
		<div className='flex h-full flex-col bg-sidebar text-sidebar-foreground'>
			{/* Top Header */}
			<div className='flex h-14 items-center justify-between gap-2 px-3'>
				<Button
					type='button'
					variant='ghost'
					className='h-10 flex-1 justify-start px-3 font-medium transition-colors hover:bg-sidebar-accent'
					onClick={onNewChat}
				>
					<Plus className='mr-2 h-4 w-4' />
					Yangi chat
				</Button>
				<Button
					type='button'
					variant='ghost'
					size='icon'
					className='h-10 w-10 md:hidden'
					onClick={onCloseSidebar}
				>
					<X className='h-4 w-4' />
				</Button>
			</div>

			{/* Search */}
			<div className='px-3 pb-2'>
				<div className='relative'>
					<Search className='pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground' />
					<Input
						type='text'
						placeholder='Chatlarni qidirish...'
						value={searchQuery}
						onChange={e => setSearchQuery(e.target.value)}
						className='h-9 border-sidebar-border bg-background pl-9 text-sm focus-visible:ring-1 focus-visible:ring-sidebar-ring shadow-sm'
					/>
					{searchQuery && (
						<button
							type='button'
							onClick={() => setSearchQuery('')}
							className='absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground'
						>
							<X className='h-3.5 w-3.5' />
						</button>
					)}
				</div>
			</div>

			{/* Chat List */}
			<ScrollArea className='min-h-0 flex-1 px-3'>
				<div className='flex flex-col gap-1 py-2'>
					{filteredChats.length === 0 && searchQuery ? (
						<div className='px-3 py-6 text-center text-xs text-muted-foreground'>
							Chatlar topilmadi
						</div>
					) : null}

					{filteredChats.map(chat => (
						<div key={chat.id} className='group relative'>
							<div
								role='button'
								tabIndex={0}
								onClick={() => onSelectChat(chat.id)}
								onKeyDown={e => {
									if (e.key === 'Enter' || e.key === ' ') {
										e.preventDefault()
										onSelectChat(chat.id)
									}
								}}
								className={cn(
									'flex h-10 w-full items-center rounded-md px-2 text-left text-sm transition-colors hover:bg-sidebar-accent',
									chat.id === activeChatId && 'bg-sidebar-accent font-medium',
								)}
							>
								<MessageSquare className='h-4 w-4 shrink-0 text-sidebar-foreground/70 mr-2' />

								<div className='flex-1 min-w-0'>
									<span className='block truncate w-full'>
										{chat.title || 'Yangi chat'}
									</span>
								</div>
								{chat.isGenerating && (
									<Loader2 className='h-3 w-3 shrink-0 animate-spin text-muted-foreground ml-2' />
								)}
							</div>
						</div>
					))}
				</div>
			</ScrollArea>

			<Separator className='bg-sidebar-border' />

			{/* Bottom Actions */}
			<div className='flex flex-col gap-1 p-2'>
				<Button
					type='button'
					variant='ghost'
					className='h-10 w-full justify-start px-3 text-sm text-sidebar-foreground/80 hover:bg-sidebar-accent hover:text-sidebar-foreground'
					onClick={toggleTheme}
				>
					{theme === 'dark' ? (
						<Sun className='mr-3 h-4 w-4' />
					) : (
						<Moon className='mr-3 h-4 w-4' />
					)}
					{theme === 'dark' ? 'Yorqin mavzu' : 'Tungi mavzu'}
				</Button>
			</div>
		</div>
	)
}
