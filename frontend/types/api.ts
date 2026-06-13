export type Role = 'Admin' | 'User'

export type AuthUser = {
	id: string
	email: string
	fullName: string
	role: Role
	lastSeenAt: string
}

export type LoginResult = {
	accessToken: string
	expiresAt: string
	user: AuthUser
}

export type ChatSession = {
	id: string
	userId: string
	title: string
	archived: boolean
	isGenerating?: boolean
	createdAt: string
	updatedAt: string
	lastMessageAt: string
}

export type MessageRole = 'system' | 'user' | 'assistant'

export type MessageStatus = 'completed' | 'failed' | 'generating'

export type TokenUsage = {
	inputTokens: number
	outputTokens: number
	totalTokens: number
}

export type ChatMessage = {
	id: string
	sessionId: string
	userId: string
	role: MessageRole
	content: string
	attachments?: Attachment[]
	status: MessageStatus
	tokenUsage: TokenUsage
	createdAt: string
}

export type ConfigItem = {
	key: string
	value?: string | null
	isSecret: boolean
	hasValue: boolean
	updatedAt: string
}

export type AdminMetrics = {
	totalInputTokens: number
	totalOutputTokens: number
	totalTokens: number
	chatStorageBytes: number
	activeUsers24h: number
	activeUsers7d: number
	totalUsers: number
	totalChats: number
	totalMessages: number
	generatedAt: string
}

export type StreamCallbacks = {
	onDelta: (delta: string) => void
	onDone: (payload: { messageId: string; usage: TokenUsage }) => void
	onError: (error: string) => void
	onTitleUpdate?: (title: string) => void
}

export type AttachmentType = 'image' | 'file'

export type Attachment = {
	id: string
	messageId: string
	type: AttachmentType
	fileName: string
	fileSize: number
	mimeType: string
	bytescaleUrl: string
	thumbnailUrl?: string
	analysis?: string
	createdAt: string
}
