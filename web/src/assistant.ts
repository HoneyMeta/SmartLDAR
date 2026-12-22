// Shared state of the assistant drawer and the command bar, so any page can open the
// assistant with a question (for example the "AI 解读" buttons).
import { reactive } from 'vue'

export interface Source {
  id: string
  doc: string
  source: string
  clause: string
  text: string
  url?: string
  builtin: boolean
}

export interface Answer {
  id: string
  text: string
  steps: { tool: string; title: string; ok: boolean; error?: string }[]
  links: { title: string; path: string }[]
  sources: Source[]
  model: string
  latency_ms: number
}

export interface Message {
  role: 'user' | 'assistant'
  text: string
  answer?: Answer
  error?: string
  feedback?: number
}

export const assistant = reactive({
  open: false,
  palette: false,
  messages: [] as Message[],
  pending: '' as string, // question to send when the drawer opens
  enterprise: '' as string, // enterprise the conversation is about; '' = the one in the header
})

export function askAssistant(question = '', enterprise = '') {
  if (enterprise) assistant.enterprise = enterprise
  assistant.pending = question
  assistant.open = true
}
