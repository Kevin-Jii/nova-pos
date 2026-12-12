/** 极简 Markdown 渲染（版本说明用）：先转义 HTML 再处理标题/粗体/代码/列表/链接，防注入。 */
export function renderMarkdown(source: string): string {
  const escaped = source
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
  const inline = (text: string) => text
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>')
  const lines = escaped.split('\n')
  const html: string[] = []
  let inList = false
  for (const raw of lines) {
    const line = raw.trimEnd()
    const heading = /^(#{1,3})\s+(.*)$/.exec(line)
    const item = /^[-*]\s+(.*)$/.exec(line.trim())
    if (item) {
      if (!inList) { html.push('<ul>'); inList = true }
      html.push(`<li>${inline(item[1])}</li>`)
      continue
    }
    if (inList) { html.push('</ul>'); inList = false }
    if (heading) {
      const level = heading[1].length + 2
      html.push(`<h${level}>${inline(heading[2])}</h${level}>`)
    } else if (line.trim()) {
      html.push(`<p>${inline(line.trim())}</p>`)
    }
  }
  if (inList) html.push('</ul>')
  return html.join('')
}
