'use client'

import { MessageList } from '@/components/message-list'
import { useChatContext } from '@/lib/chat-context'

export default function HomePage() {
	const { messages, isStreaming } = useChatContext()

	return (
		<main className="flex flex-col flex-1 min-h-0 overflow-hidden">
			<MessageList messages={messages} isStreaming={isStreaming} />
		</main>
	)
}
