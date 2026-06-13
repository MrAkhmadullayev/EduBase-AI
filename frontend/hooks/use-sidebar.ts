'use client'

import { useCallback, useEffect, useState } from 'react'

const STORAGE_KEY = 'edubase-sidebar'

export function useSidebar() {
	const [isOpen, setIsOpen] = useState(true)
	const [isMobile, setIsMobile] = useState(false)

	useEffect(() => {
		const mq = window.matchMedia('(max-width: 767px)')
		const handleChange = (e: MediaQueryListEvent | MediaQueryList) => {
			const mobile = 'matches' in e ? e.matches : (e as MediaQueryListEvent).matches
			setIsMobile(mobile)
			if (mobile) {
				setIsOpen(false)
			} else {
				const stored = localStorage.getItem(STORAGE_KEY)
				setIsOpen(stored !== 'false')
			}
		}

		handleChange(mq)
		mq.addEventListener('change', handleChange)
		return () => mq.removeEventListener('change', handleChange)
	}, [])

	const toggle = useCallback(() => {
		setIsOpen(prev => {
			const next = !prev
			localStorage.setItem(STORAGE_KEY, String(next))
			return next
		})
	}, [])

	const close = useCallback(() => {
		setIsOpen(false)
	}, [])

	const open = useCallback(() => {
		setIsOpen(true)
		localStorage.setItem(STORAGE_KEY, 'true')
	}, [])

	return { isOpen, isMobile, toggle, close, open }
}
