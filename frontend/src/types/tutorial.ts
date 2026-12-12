export interface TutorialSection {
  id: string
  title: string
  intro: string
  steps?: { title: string; body: string }[]
  image?: { src: string; alt: string; caption: string }
  note?: string
  snippets?: { label: string; content: string }[]
  links?: { label: string; href: string }[]
}
export interface TutorialFaq { question: string; answer: string }
