import { useCallback, useState } from 'react'
import { ToastContext } from './toast-context.js'
import { CheckCircle2, X } from 'lucide-react'

export function ToastProvider({ children }) {
  const [toasts, setToasts] = useState([])
  const dismiss = useCallback((id) => {
    setToasts((current) => current.map((toast) => toast.id === id ? { ...toast, leaving: true } : toast))
    window.setTimeout(() => setToasts((current) => current.filter((toast) => toast.id !== id)), 180)
  }, [])
  const notify = useCallback((message) => {
    const id = Date.now() + Math.random()
    setToasts((current) => [...current.slice(-2), { id, message, leaving: false }])
    window.setTimeout(() => dismiss(id), 4500)
  }, [dismiss])
  return (
    <ToastContext.Provider value={notify}>
      {children}
      <div className="pointer-events-none fixed bottom-5 right-5 z-50 space-y-2" aria-live="polite">
        {toasts.map((toast) => (
          <div key={toast.id} className={`pointer-events-auto flex max-w-sm items-center gap-3 rounded-xl bg-navy px-4 py-3 text-sm font-medium text-white shadow-xl transition-[opacity,transform] duration-200 ease-[cubic-bezier(0.23,1,0.32,1)] motion-reduce:transition-opacity ${toast.leaving ? 'translate-y-2 opacity-0' : 'translate-y-0 opacity-100'}`}>
            <CheckCircle2 size={18} className="shrink-0 text-emerald-300" />
            <span>{toast.message}</span>
            <button type="button" aria-label="Dismiss notification" className="ml-1 rounded p-1 transition-[background-color,transform] duration-150 hover:bg-white/10 active:scale-[0.97]" onClick={() => dismiss(toast.id)}><X size={16} /></button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  )
}
