'use client'

import { useCallback, useEffect, useState } from 'react'

type Theme = 'light' | 'dark'

const STORAGE_KEY = 'edubase-theme'

export function useTheme() {
	const [theme, setTheme] = useState<Theme>('dark')

	useEffect(() => {
		const stored = localStorage.getItem(STORAGE_KEY) as Theme | null
		const systemDark = window.matchMedia(
			'(prefers-color-scheme: dark)',
		).matches
		const initial = stored || (systemDark ? 'dark' : 'light')
		setTheme(initial)
		document.documentElement.classList.toggle('dark', initial === 'dark')
	}, [])

	const toggleTheme = useCallback(() => {
		setTheme(prev => {
			const next = prev === 'dark' ? 'light' : 'dark'
			localStorage.setItem(STORAGE_KEY, next)
			document.documentElement.classList.toggle('dark', next === 'dark')
			return next
		})
	}, [])

	return { theme, toggleTheme }
}
