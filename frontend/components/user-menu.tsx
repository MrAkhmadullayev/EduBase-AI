'use client'

import { LogOut, User as UserIcon } from 'lucide-react'
import { useState } from 'react'

import { ProfileModal } from '@/components/profile-modal'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import type { AuthUser } from '@/types/api'

function initials(name: string) {
	return name
		.split(' ')
		.filter(Boolean)
		.slice(0, 2)
		.map(part => part[0]?.toUpperCase())
		.join('')
}

export function UserMenu({
	user,
	onLogout,
}: {
	user: AuthUser
	onLogout: () => void
}) {
	const [menuOpen, setMenuOpen] = useState(false)
	const [profileOpen, setProfileOpen] = useState(false)

	return (
		<div className="relative">
			<Button
				type="button"
				variant="ghost"
				className="flex h-9 items-center gap-2 rounded-full px-2 hover:bg-secondary/80"
				onClick={() => setMenuOpen(!menuOpen)}
			>
				<Avatar className="h-6 w-6 shrink-0 border border-border">
					<AvatarFallback className="bg-primary/10 text-primary text-[10px] font-semibold">
						{initials(user.fullName)}
					</AvatarFallback>
				</Avatar>
				<span className="text-sm font-medium hidden sm:inline-block">
					{user.fullName}
				</span>
			</Button>

			{menuOpen && (
				<>
					<div
						className="fixed inset-0 z-40"
						onClick={() => setMenuOpen(false)}
					/>
					<div className="absolute right-0 top-full z-50 mt-1 w-56 overflow-hidden rounded-xl border border-border bg-popover p-1 shadow-lg animate-fade-in">
						<div className="px-3 py-2">
							<p className="truncate text-sm font-medium">{user.fullName}</p>
							<p className="truncate text-xs text-muted-foreground">{user.email}</p>
						</div>
						<Separator className="my-1" />
						<Button
							type="button"
							variant="ghost"
							className="h-9 w-full justify-start px-3 text-sm font-normal"
							onClick={() => {
								setProfileOpen(true)
								setMenuOpen(false)
							}}
						>
							<UserIcon className="mr-2 h-4 w-4" />
							Profil
						</Button>
						<Button
							type="button"
							variant="ghost"
							className="h-9 w-full justify-start px-3 text-sm font-normal text-destructive hover:bg-destructive/10 hover:text-destructive"
							onClick={onLogout}
						>
							<LogOut className="mr-2 h-4 w-4" />
							Chiqish
						</Button>
					</div>
				</>
			)}

			<ProfileModal
				open={profileOpen}
				onOpenChange={setProfileOpen}
				user={user}
			/>
		</div>
	)
}
