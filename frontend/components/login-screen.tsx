'use client'

import { AlertCircle, Eye, EyeOff, GraduationCap, Loader2 } from 'lucide-react'
import { useRouter } from 'next/navigation'
import { FormEvent, useState } from 'react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAuth } from '@/hooks/use-auth'

export function LoginScreen() {
	const router = useRouter()
	const { login } = useAuth()
	const [email, setEmail] = useState('')
	const [password, setPassword] = useState('')
	const [showPassword, setShowPassword] = useState(false)
	const [error, setError] = useState('')
	const [submitting, setSubmitting] = useState(false)

	async function onSubmit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault()
		setError('')
		setSubmitting(true)
		try {
			await login(email, password)
			router.replace('/')
		} catch (err) {
			setError(err instanceof Error ? err.message : 'Login failed')
		} finally {
			setSubmitting(false)
		}
	}

	return (
		<main className='relative flex min-h-screen items-center justify-center overflow-hidden bg-background'>
			{/* Animated gradient background */}
			<div className='absolute inset-0 z-0 bg-gradient-to-br from-indigo-50/50 via-background to-purple-50/50 dark:from-indigo-950/20 dark:via-background dark:to-purple-900/20 animate-gradient' />

			{/* Decorative blur blobs */}
			<div className='absolute top-1/4 left-1/4 h-96 w-96 -translate-x-1/2 -translate-y-1/2 rounded-full bg-indigo-500/10 blur-[120px]' />
			<div className='absolute bottom-1/4 right-1/4 h-96 w-96 translate-x-1/2 translate-y-1/2 rounded-full bg-purple-500/10 blur-[120px]' />

			<div className='relative z-10 w-full max-w-[400px] p-6 animate-fade-in'>
				<div className='rounded-2xl border border-white/20 dark:border-white/10 bg-white/70 dark:bg-black/40 p-8 shadow-2xl backdrop-blur-xl transition-all'>
					<div className='mb-8 flex flex-col items-center text-center'>
						<div className='mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-indigo-500 to-purple-600 shadow-lg shadow-indigo-500/30'>
							<GraduationCap className='h-7 w-7 text-white' />
						</div>
						<h1 className='mb-2 text-2xl font-bold tracking-tight text-foreground'>
							EduBase AI
						</h1>
						<p className='text-sm text-muted-foreground'>
							AI yordamchingizga xush kelibsiz
						</p>
					</div>

					<form onSubmit={onSubmit} className='space-y-5'>
						<div className='space-y-2'>
							<Label
								htmlFor='email'
								className='text-xs font-medium uppercase tracking-wider text-muted-foreground'
							>
								Email
							</Label>
							<Input
								id='email'
								type='email'
								autoComplete='email'
								placeholder='Email manzilingiz'
								value={email}
								onChange={e => setEmail(e.target.value)}
								className='h-11 bg-background/50 border-border/50 focus-visible:ring-indigo-500/50 transition-all'
								required
							/>
						</div>

						<div className='space-y-2'>
							<Label
								htmlFor='password'
								className='text-xs font-medium uppercase tracking-wider text-muted-foreground'
							>
								Parol
							</Label>
							<div className='relative'>
								<Input
									id='password'
									type={showPassword ? 'text' : 'password'}
									autoComplete='current-password'
									placeholder='••••••••'
									value={password}
									onChange={e => setPassword(e.target.value)}
									className='h-11 pr-10 bg-background/50 border-border/50 focus-visible:ring-indigo-500/50 transition-all'
									required
								/>
								<button
									type='button'
									onClick={() => setShowPassword(!showPassword)}
									className='absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground transition-colors'
									aria-label={
										showPassword ? 'Parolni yashirish' : "Parolni ko'rsatish"
									}
								>
									{showPassword ? (
										<EyeOff className='h-4 w-4' />
									) : (
										<Eye className='h-4 w-4' />
									)}
								</button>
							</div>
						</div>

						{error && (
							<div className='flex items-center gap-2 rounded-lg border border-destructive/20 bg-destructive/10 p-3 text-sm text-destructive animate-fade-in'>
								<AlertCircle className='h-4 w-4 shrink-0' />
								<span>{error}</span>
							</div>
						)}

						<Button
							type='submit'
							disabled={submitting}
							className='h-11 w-full bg-gradient-to-r from-indigo-500 to-purple-600 hover:from-indigo-600 hover:to-purple-700 text-white font-medium shadow-md shadow-indigo-500/20 transition-all active:scale-[0.98]'
						>
							{submitting ? (
								<>
									<Loader2 className='mr-2 h-4 w-4 animate-spin' />
									Kirilmoqda...
								</>
							) : (
								'Kirish'
							)}
						</Button>
					</form>
				</div>
			</div>
		</main>
	)
}
