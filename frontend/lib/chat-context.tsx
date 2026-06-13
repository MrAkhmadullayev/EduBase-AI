'use client'

import { usePathname, useRouter } from 'next/navigation'
import {
	createContext,
	useCallback,
	useContext,
	useEffect,
	useMemo,
	useRef,
	useState,
	type ReactNode,
} from 'react'

import type { FileData } from '@/components/file-upload'
import { useAuth } from '@/hooks/use-auth'
import {
	createChat,
	deleteChat,
	listChats,
	listMessages,
	streamChat,
	updateChatTitle,
} from '@/lib/api'
import type { ChatMessage, ChatSession, TokenUsage, Attachment } from '@/types/api'

type ChatContextType = {
	/* data */
	chats: ChatSession[]
	activeChatId: string | null
	activeChat: ChatSession | null
	messages: ChatMessage[]
	isStreaming: boolean
	error: string
	user: ReturnType<typeof useAuth>['user']
	token: string | null
	loading: boolean

	/* actions */
	sendMessage: (content: string, file?: FileData | null) => Promise<void>
	stopStreaming: () => void
	onNewChat: () => Promise<void>
	onDeleteChat: (id: string) => Promise<void>
	onUpdateTitle: (id: string, title: string) => Promise<void>
	selectChat: (id: string) => void
	clearError: () => void
	logout: () => void
}

const ChatContext = createContext<ChatContextType | null>(null)

export function useChatContext() {
	const ctx = useContext(ChatContext)
	if (!ctx) {
		throw new Error('useChatContext must be used within ChatProvider')
	}
	return ctx
}

export function ChatProvider({ children }: { children: ReactNode }) {
	const router = useRouter()
	const pathname = usePathname()
	const { token, user, loading, logout } = useAuth()

	const [chats, setChats] = useState<ChatSession[]>([])
	const [messages, setMessages] = useState<ChatMessage[]>([])
	const [isStreaming, setIsStreaming] = useState(false)
	const [error, setError] = useState('')
	const abortRef = useRef<AbortController | null>(null)
	const chatsLoadedRef = useRef(false)
	const ignoreFetchForChatIdRef = useRef<string | null>(null)

	/* derive active chat ID from URL */
	const activeChatId = useMemo(() => {
		const match = pathname.match(/\/chat\/(.+)/)
		return match ? match[1] : null
	}, [pathname])

	const activeChat = useMemo(
		() => chats.find(c => c.id === activeChatId) ?? null,
		[activeChatId, chats],
	)

	/* redirect if not authenticated */
	useEffect(() => {
		if (!loading && !token) {
			router.replace('/login')
		}
	}, [loading, router, token])

	/* load chats on mount */
	useEffect(() => {
		if (!token || chatsLoadedRef.current) return
		chatsLoadedRef.current = true
		listChats(token)
			.then(setChats)
			.catch(err => setError(err instanceof Error ? err.message : 'Failed'))
	}, [token])

	/* load messages when active chat changes */
	useEffect(() => {
		if (!token || !activeChatId) {
			setMessages([])
			return
		}
		if (ignoreFetchForChatIdRef.current === activeChatId) {
			ignoreFetchForChatIdRef.current = null
			return
		}
		listMessages(token, activeChatId)
			.then(setMessages)
			.catch(err => setError(err instanceof Error ? err.message : 'Failed'))
	}, [activeChatId, token])

	/* poll if active chat is generating */
	useEffect(() => {
		if (!token || !activeChatId) return
		const activeChat = chats.find(c => c.id === activeChatId)
		if (!activeChat?.isGenerating) return

		const interval = setInterval(async () => {
			try {
				const msgs = await listMessages(token, activeChatId)
				setMessages(msgs)
				
				const freshChats = await listChats(token)
				setChats(freshChats)
			} catch (err) {
				// ignore
			}
		}, 1000)

		return () => clearInterval(interval)
	}, [token, chats, activeChatId])

	const displayIsStreaming = isStreaming || !!activeChat?.isGenerating

	/* send message */
	const sendMessage = useCallback(
		async (content: string, file?: FileData | null) => {
			if (!token || isStreaming) return

			let text = content.trim()
			if (!text && !file) return

			let attachments: Attachment[] | undefined
			if (file) {
				attachments = [{
					id: `local-attachment-${Date.now()}`,
					messageId: '',
					type: file.file.type.startsWith('image/') ? 'image' : 'file',
					fileName: file.file.name,
					fileSize: file.file.size,
					mimeType: file.file.type,
					bytescaleUrl: file.url || '',
					thumbnailUrl: file.thumbnailUrl,
					analysis: file.analysis,
					createdAt: new Date().toISOString()
				}]


			}

			setError('')
			setIsStreaming(true)

			let chatId = activeChatId
			if (!chatId) {
				try {
					const chat = await createChat(token)
					setChats(prev => [chat, ...prev])
					chatId = chat.id
					ignoreFetchForChatIdRef.current = chatId
					router.push(`/chat/${chatId}`)
				} catch (err) {
					setError(err instanceof Error ? err.message : 'Failed to create chat')
					setIsStreaming(false)
					return
				}
			}

			const now = new Date().toISOString()
			const userMsg: ChatMessage = {
				id: `local-user-${now}`,
				sessionId: chatId,
				userId: user?.id ?? 'me',
				role: 'user',
				content: text,
				attachments: attachments,
				status: 'completed',
				tokenUsage: { inputTokens: 0, outputTokens: 0, totalTokens: 0 },
				createdAt: now,
			}
			const localAssistantId = `local-assistant-${now}`
			const assistantMsg: ChatMessage = {
				id: localAssistantId,
				sessionId: chatId,
				userId: user?.id ?? 'me',
				role: 'assistant',
				content: '',
				status: 'generating',
				tokenUsage: { inputTokens: 0, outputTokens: 0, totalTokens: 0 },
				createdAt: now,
			}
			setMessages(prev => [...prev, userMsg, assistantMsg])

			const controller = new AbortController()
			abortRef.current = controller

			try {
				await streamChat(
					token,
					chatId,
					text,
					attachments,
					{
						onDelta(delta) {
							setMessages(prev =>
								prev.map(m =>
									m.id === localAssistantId
										? { ...m, content: m.content + delta }
										: m,
								),
							)
						},
						onDone(payload) {
							setMessages(prev =>
								prev.map(m =>
									m.id === localAssistantId
										? {
												...m,
												id: payload.messageId,
												status: 'completed',
												tokenUsage: payload.usage as TokenUsage,
											}
										: m,
								),
							)
						},
						onTitleUpdate(title) {
							setChats(prev =>
								prev.map(c =>
									c.id === chatId ? { ...c, title } : c,
								),
							)
						},
						onError(message) {
							setError(message)
							setMessages(prev =>
								prev.map(m =>
									m.id === localAssistantId
										? { ...m, status: 'failed' }
										: m,
								),
							)
						},
					},
					controller.signal,
				)

				/* refresh from server after streaming completes */
				const [freshChats, freshMessages] = await Promise.all([
					listChats(token),
					listMessages(token, chatId),
				])
				setChats(freshChats)
				setMessages(freshMessages)
			} catch (err) {
				if ((err as Error).name !== 'AbortError') {
					setError(err instanceof Error ? err.message : 'Streaming failed')
					setMessages(prev =>
						prev.map(m =>
							m.id === localAssistantId
								? { ...m, status: 'failed' }
								: m,
						),
					)
				}
			} finally {
				setIsStreaming(false)
				abortRef.current = null
			}
		},
		[activeChatId, isStreaming, router, token, user?.id],
	)

	const stopStreaming = useCallback(() => {
		abortRef.current?.abort()
		setIsStreaming(false)
	}, [])

	const onNewChat = useCallback(async () => {
		router.push('/')
		setMessages([])
	}, [router])

	const onDeleteChat = useCallback(
		async (id: string) => {
			if (!token) return
			try {
				await deleteChat(token, id)
				setChats(prev => prev.filter(c => c.id !== id))
				if (activeChatId === id) {
					router.push('/')
					setMessages([])
				}
			} catch (err) {
				setError(err instanceof Error ? err.message : 'Failed')
			}
		},
		[activeChatId, router, token],
	)

	const onUpdateTitle = useCallback(
		async (id: string, title: string) => {
			if (!token) return
			try {
				await updateChatTitle(token, id, title)
				setChats(prev =>
					prev.map(c => (c.id === id ? { ...c, title } : c)),
				)
			} catch (err) {
				setError(err instanceof Error ? err.message : 'Failed')
			}
		},
		[token],
	)

	const selectChat = useCallback(
		(id: string) => {
			router.push(`/chat/${id}`)
		},
		[router],
	)

	const clearError = useCallback(() => setError(''), [])

	const value = useMemo<ChatContextType>(
		() => ({
			chats,
			activeChatId,
			activeChat,
			messages,
			isStreaming: displayIsStreaming,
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
		}),
		[
			chats,
			activeChatId,
			activeChat,
			messages,
			displayIsStreaming,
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
		],
	)

	return <ChatContext.Provider value={value}>{children}</ChatContext.Provider>
}
