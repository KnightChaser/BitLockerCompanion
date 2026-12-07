import { useState } from 'react'
import { Tooltip, tokens } from '@fluentui/react-components'

interface CopyableCodeProps {
  value: string
  display?: string
}

export function CopyableCode({ value, display }: CopyableCodeProps) {
  const [copied, setCopied] = useState(false)

  const handleCopy = () => {
    void navigator.clipboard?.writeText(value).then(() => {
      setCopied(true)
      setTimeout(() => setCopied(false), 1200)
    })
  }

  return (
    <Tooltip content={copied ? 'Copied!' : 'Copy'} relationship="label">
      <code
        role="button"
        tabIndex={0}
        onClick={handleCopy}
        onKeyDown={(e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault()
            handleCopy()
          }
        }}
        style={{
          fontFamily: 'Consolas, "Cascadia Mono", monospace',
          fontSize: '0.92em',
          backgroundColor: tokens.colorNeutralBackground4,
          padding: '1px 5px',
          borderRadius: 4,
          cursor: 'pointer',
          userSelect: 'all',
        }}
      >
        {display ?? value}
      </code>
    </Tooltip>
  )
}
