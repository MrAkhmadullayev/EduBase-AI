'use client'

import { Clock, Mail, Shield, KeyRound } from 'lucide-react'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
} from '@/components/ui/dialog'
import { Separator } from '@/components/ui/separator'

interface ProfileModalProps {
	open: boolean
	onOpenChange: (open: boolean) => void
	user: {
		id: string
		email: string
		fullName: string
		role: string
		lastSeenAt: string
	}
}

function initials(name: string) {
	return name
		.split(' ')
		.filter(Boolean)
		.slice(0, 2)
		.map(part => part[0]?.toUpperCase())
		.join('')
}

function formatDate(isoString: string) {
	try {
		return new Intl.DateTimeFormat('uz-UZ', {
			year: 'numeric',
			month: 'long',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit',
		}).format(new Date(isoString))
	} catch {
		return isoString
	}
}

export function ProfileModal({ open, onOpenChange, user }: ProfileModalProps) {
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent className="sm:max-w-[425px] overflow-hidden p-0 border-border shadow-xl">
				{/* Top Header Background */}
				<div className="h-24 bg-gradient-to-r from-indigo-500 to-purple-600 relative">
					<div className="absolute -bottom-10 left-1/2 -translate-x-1/2 rounded-full p-1 bg-background">
						<Avatar className="h-20 w-20 border-2 border-background shadow-md">
							<AvatarFallback className="bg-gradient-to-br from-indigo-100 to-purple-100 dark:from-indigo-900 dark:to-purple-900 text-indigo-700 dark:text-indigo-300 text-xl font-bold">
								{initials(user.fullName)}
							</AvatarFallback>
						</Avatar>
					</div>
				</div>

				<DialogHeader className="pt-14 pb-2 px-6 text-center">
					<DialogTitle className="text-xl font-bold tracking-tight">
						{user.fullName}
					</DialogTitle>
					<div className="mt-1 flex justify-center">
						<Badge variant="secondary" className="font-medium bg-secondary text-secondary-foreground">
							{user.role}
						</Badge>
					</div>
				</DialogHeader>

				<Separator className="my-2" />

				<div className="px-6 py-4 space-y-4">
					<div className="flex items-center gap-4 text-sm">
						<div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-secondary text-muted-foreground">
							<Mail className="h-4 w-4" />
						</div>
						<div className="flex flex-col min-w-0">
							<span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">Email</span>
							<span className="font-medium truncate">{user.email}</span>
						</div>
					</div>

					<div className="flex items-center gap-4 text-sm">
						<div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-secondary text-muted-foreground">
							<Shield className="h-4 w-4" />
						</div>
						<div className="flex flex-col min-w-0">
							<span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">Rol</span>
							<span className="font-medium">{user.role}</span>
						</div>
					</div>

					<div className="flex items-center gap-4 text-sm">
						<div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-secondary text-muted-foreground">
							<Clock className="h-4 w-4" />
						</div>
						<div className="flex flex-col min-w-0">
							<span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">Oxirgi kirish</span>
							<span className="font-medium">{formatDate(user.lastSeenAt)}</span>
						</div>
					</div>
				</div>

				<div className="bg-secondary/30 p-6 pt-4 mt-2">
					<Button 
						variant="outline" 
						className="w-full justify-between border-border bg-background hover:bg-secondary/50 group"
						disabled
						title="Tez kunda"
					>
						<span className="flex items-center gap-2 text-muted-foreground">
							<KeyRound className="h-4 w-4" />
							Parolni o'zgartirish
						</span>
						<Badge variant="outline" className="text-[10px] uppercase font-semibold text-muted-foreground">
							Tez kunda
						</Badge>
					</Button>
				</div>
			</DialogContent>
		</Dialog>
	)
}
