import { Fragment, useState } from 'react';
import { Check, Copy } from 'lucide-react';
import { toast } from 'sonner';
import { cn } from '@/lib/utils';

interface MarkdownMessageProps {
  content: string;
}

function renderInline(text: string): React.ReactNode[] {
  // Tokenize inline code (`...`), bold (**...**), italic (*...*), and links ([label](url))
  const parts: React.ReactNode[] = [];
  const tokenRe = /(`[^`]+`|\*\*[^*]+\*\*|\*[^*]+\*|\[[^\]]+\]\(https?:\/\/[^)]+\))/g;
  let lastIdx = 0;
  let match: RegExpExecArray | null;
  let keyIdx = 0;

  while ((match = tokenRe.exec(text)) !== null) {
    if (match.index > lastIdx) {
      parts.push(text.slice(lastIdx, match.index));
    }
    const token = match[0];
    if (token.startsWith('`') && token.endsWith('`')) {
      parts.push(
        <code
          key={`ic-${keyIdx++}`}
          className="rounded bg-canvas px-1.5 py-0.5 font-mono text-[12px] text-burgundy"
        >
          {token.slice(1, -1)}
        </code>,
      );
    } else if (token.startsWith('**') && token.endsWith('**')) {
      parts.push(
        <strong key={`b-${keyIdx++}`} className="font-semibold text-ink">
          {token.slice(2, -2)}
        </strong>,
      );
    } else if (token.startsWith('*') && token.endsWith('*')) {
      parts.push(
        <em key={`em-${keyIdx++}`} className="italic">
          {token.slice(1, -1)}
        </em>,
      );
    } else if (token.startsWith('[')) {
      const linkMatch = token.match(/^\[([^\]]+)\]\((https?:\/\/[^)]+)\)$/);
      if (linkMatch) {
        parts.push(
          <a
            key={`a-${keyIdx++}`}
            href={linkMatch[2]}
            target="_blank"
            rel="noopener noreferrer"
            className="underline decoration-burgundy/50 underline-offset-2 hover:text-burgundy"
          >
            {linkMatch[1]}
          </a>,
        );
      } else {
        parts.push(token);
      }
    }
    lastIdx = match.index + token.length;
  }

  if (lastIdx < text.length) {
    parts.push(text.slice(lastIdx));
  }
  return parts;
}

function CodeBlock({ language, code }: { language: string; code: string }) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(code);
      setCopied(true);
      toast.success('Blok kode disalin.');
      setTimeout(() => setCopied(false), 1800);
    } catch {
      toast.error('Gagal menyalin kode.');
    }
  };

  return (
    <div className="my-2 overflow-hidden rounded-lg border border-subtle bg-[#1E181B] text-[#F5EFE8]">
      <div className="flex items-center justify-between border-b border-white/10 bg-black/20 px-3 py-1.5">
        <span className="font-mono text-[11px] uppercase tracking-wider text-[#B8ABA5]">
          {language || 'kode'}
        </span>
        <button
          type="button"
          onClick={() => void handleCopy()}
          className="inline-flex items-center gap-1 rounded px-2 py-0.5 font-mono text-[11px] text-[#F5EFE8] transition-colors hover:bg-white/10"
        >
          {copied ? <Check className="h-3 w-3 text-[#6C9878]" /> : <Copy className="h-3 w-3" />}
          <span>{copied ? 'Disalin' : 'Salin'}</span>
        </button>
      </div>
      <pre className="overflow-x-auto p-3 font-mono text-xs leading-relaxed">
        <code>{code}</code>
      </pre>
    </div>
  );
}

export function MarkdownMessage({ content }: MarkdownMessageProps) {
  // Split content cleanly into fenced code blocks vs standard markdown blocks
  const segments: Array<{ kind: 'code'; lang: string; text: string } | { kind: 'md'; text: string }> =
    [];
  const fenceRe = /```([a-zA-Z0-9_-]*)\n([\s\S]*?)```/g;
  let last = 0;
  let match: RegExpExecArray | null;

  while ((match = fenceRe.exec(content)) !== null) {
    if (match.index > last) {
      segments.push({ kind: 'md', text: content.slice(last, match.index) });
    }
    segments.push({
      kind: 'code',
      lang: match[1] ?? '',
      text: (match[2] ?? '').replace(/\n$/, ''),
    });
    last = match.index + match[0].length;
  }
  if (last < content.length) {
    segments.push({ kind: 'md', text: content.slice(last) });
  }

  return (
    <div className="space-y-2 text-sm leading-relaxed text-ink">
      {segments.map((seg, idx) => {
        if (seg.kind === 'code') {
          return <CodeBlock key={`cb-${idx}`} language={seg.lang} code={seg.text} />;
        }
        return <Fragment key={`md-${idx}`}>{renderMarkdownBlocks(seg.text)}</Fragment>;
      })}
    </div>
  );
}

function renderMarkdownBlocks(raw: string): React.ReactNode[] {
  const lines = raw.split(/\r?\n/);
  const nodes: React.ReactNode[] = [];
  let i = 0;

  while (i < lines.length) {
    const line = lines[i] ?? '';
    const trimmed = line.trim();

    if (!trimmed) {
      i++;
      continue;
    }

    // Headings (#, ##, ###)
    const headingMatch = trimmed.match(/^(#{1,3})\s+(.+)$/);
    if (headingMatch) {
      const level = headingMatch[1]!.length;
      const body = headingMatch[2]!;
      nodes.push(
        <p
          key={`h-${i}`}
          className={cn(
            'font-semibold text-ink',
            level === 1 ? 'text-base' : level === 2 ? 'text-sm' : 'text-[13px]',
          )}
        >
          {renderInline(body)}
        </p>,
      );
      i++;
      continue;
    }

    // Blockquote
    if (trimmed.startsWith('>')) {
      const quoteLines: string[] = [];
      while (i < lines.length && lines[i]!.trim().startsWith('>')) {
        quoteLines.push(lines[i]!.trim().replace(/^>\s?/, ''));
        i++;
      }
      nodes.push(
        <blockquote
          key={`bq-${i}`}
          className="border-l-2 border-gold bg-canvas/60 px-3 py-1.5 text-xs italic text-ink-secondary"
        >
          {renderInline(quoteLines.join(' '))}
        </blockquote>,
      );
      continue;
    }

    // Markdown Table (header |---| separator + body rows)
    if (
      trimmed.startsWith('|') &&
      i + 1 < lines.length &&
      /^\|[\s:-]+\|/.test(lines[i + 1]!.trim())
    ) {
      const parseCells = (rowStr: string) =>
        rowStr
          .trim()
          .replace(/^\|/, '')
          .replace(/\|$/, '')
          .split('|')
          .map((c) => c.trim());

      const headers = parseCells(trimmed);
      i += 2; // skip header + separator line
      const bodyRows: string[][] = [];
      while (i < lines.length && lines[i]!.trim().startsWith('|')) {
        bodyRows.push(parseCells(lines[i]!));
        i++;
      }

      nodes.push(
        <div key={`tbl-${i}`} className="my-2 overflow-x-auto rounded-md border border-subtle">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-subtle bg-canvas font-semibold text-ink">
              <tr>
                {headers.map((h, hi) => (
                  <th key={hi} className="px-2.5 py-1.5">
                    {renderInline(h)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-subtle bg-surface">
              {bodyRows.map((row, ri) => (
                <tr key={ri}>
                  {row.map((cell, ci) => (
                    <td key={ci} className="px-2.5 py-1.5 text-ink-secondary">
                      {renderInline(cell)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>,
      );
      continue;
    }

    // Unordered list
    if (/^[-*]\s+/.test(trimmed)) {
      const items: string[] = [];
      while (i < lines.length && /^[-*]\s+/.test(lines[i]!.trim())) {
        items.push(lines[i]!.trim().replace(/^[-*]\s+/, ''));
        i++;
      }
      nodes.push(
        <ul key={`ul-${i}`} className="list-disc space-y-1 pl-5 text-[13px]">
          {items.map((it, idx) => (
            <li key={idx}>{renderInline(it)}</li>
          ))}
        </ul>,
      );
      continue;
    }

    // Ordered list
    if (/^\d+\.\s+/.test(trimmed)) {
      const items: string[] = [];
      while (i < lines.length && /^\d+\.\s+/.test(lines[i]!.trim())) {
        items.push(lines[i]!.trim().replace(/^\d+\.\s+/, ''));
        i++;
      }
      nodes.push(
        <ol key={`ol-${i}`} className="list-decimal space-y-1 pl-5 text-[13px]">
          {items.map((it, idx) => (
            <li key={idx}>{renderInline(it)}</li>
          ))}
        </ol>,
      );
      continue;
    }

    // Paragraph
    const paraLines: string[] = [trimmed];
    i++;
    while (
      i < lines.length &&
      lines[i]!.trim() !== '' &&
      !/^(#{1,3}\s+|>|\||[-*]\s+|\d+\.\s+)/.test(lines[i]!.trim())
    ) {
      paraLines.push(lines[i]!.trim());
      i++;
    }
    nodes.push(
      <p key={`p-${i}`} className="text-[13px] leading-relaxed">
        {renderInline(paraLines.join(' '))}
      </p>,
    );
  }

  return nodes;
}
