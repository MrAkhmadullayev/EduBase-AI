'use client'

import { useEffect } from 'react'
import { useChatContext } from '@/lib/chat-context'
import { MessageList } from '@/components/message-list'
import { useParams, useRouter } from 'next/navigation'

export default function ChatPage() {
	const params = useParams()
	const id = params.id as string
	const router = useRouter()
	const { activeChatId, messages, isStreaming, error, selectChat } = useChatContext()

	useEffect(() => {
		if (id && id !== activeChatId) {
			selectChat(id)
		}
	}, [id, activeChatId, selectChat])

	return (
		<main className="flex flex-col flex-1 min-h-0 overflow-hidden">
			<MessageList messages={messages} isStreaming={isStreaming} />
		</main>
	)
}
