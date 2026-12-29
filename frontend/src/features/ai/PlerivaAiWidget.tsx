import { useEffect, useRef, useState } from 'react';
import { Bot, Check, Copy, RotateCcw, Send, X } from 'lucide-react';
import { toast } from 'sonner';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { type AiHistoryTurn, stripClientThinkTags, useAiChat } from '@/lib/api/ai';
import { cn } from '@/lib/utils';
import { MarkdownMessage } from './MarkdownMessage';

interface ChatMessage extends AiHistoryTurn {
  id: string;
  sourceTier?: string;
}

const QUICK_SUGGESTIONS: { label: string; prompt: string }[] = [
  {
    label: 'Jadwal Hari Ini',
    prompt: 'Apa saja jadwal kuliah, rutinitas, agenda, dan tugas yang harus saya perhatikan hari ini?',
  },
  {
    label: 'Jadwal Besok',
    prompt: 'Rangkumkan jadwal dan persiapan saya untuk besok.',
  },
  {
    label: 'Prioritas Deadline',
    prompt: 'Bantu urutkan prioritas deadline tugas saya saat ini agar tidak menumpuk.',
  },
  {
    label: 'Bagi Waktu Organisasi',
    prompt: 'Bagaimana strategi membagi waktu antara kuliah dan agenda organisasi minggu ini?',
  },
  {
    label: 'Tanya Apapun / Coding',
    prompt: 'Bantu jelaskan konsep atau debug potongan kode berikut secara ringkas:',
  },
];

export function PlerivaAiWidget() {
  const [open, setOpen] = useState(false);
  const [input, setInput] = useState('');
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);

  const aiChat = useAiChat();
  const scrollEndRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (open) {
      scrollEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }
  }, [open, messages, aiChat.isPending]);

  const sendMessage = async (rawText: string) => {
    const trimmed = rawText.trim();
    if (!trimmed || aiChat.isPending) return;

    const historySlice: AiHistoryTurn[] = messages.slice(-6).map((m) => ({
      role: m.role,
      content: m.content,
    }));

    const userMsg: ChatMessage = {
      id: `u-${Date.now()}`,
      role: 'user',
      content: trimmed,
    };
    setMessages((prev) => [...prev, userMsg]);
    setInput('');

    try {
      const res = await aiChat.mutateAsync({
        message: trimmed,
        history: historySlice,
      });

      const assistantMsg: ChatMessage = {
        id: `a-${Date.now()}`,
        role: 'assistant',
        content: stripClientThinkTags(res.reply),
        sourceTier: res.sourceTier,
      };
      setMessages((prev) => [...prev, assistantMsg]);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Pleriva AI gagal merespons.');
    }
  };

  const handleCopyFullMessage = async (msg: ChatMessage) => {
    try {
      await navigator.clipboard.writeText(msg.content);
      setCopiedId(msg.id);
      toast.success('Seluruh pesan disalin.');
      setTimeout(() => setCopiedId(null), 1800);
    } catch {
      toast.error('Gagal menyalin pesan.');
    }
  };

  const handleQuickPrompt = (prompt: string, isCoding: boolean) => {
    if (isCoding) {
      setInput(prompt + ' ');
      return;
    }
    void sendMessage(prompt);
  };

  return (
    <>
      {/* Floating Launcher — Positioned safely above mobile 5-tab bar + center elevated button */}
      {!open && (
        <button
          type="button"
          onClick={() => setOpen(true)}
          aria-label="Buka Asisten Pleriva AI"
          data-tour="pleriva-ai"
          className="fixed bottom-24 right-4 z-40 inline-flex h-12 items-center gap-2 rounded-full border border-subtle bg-burgundy px-4 text-sm font-semibold text-[#FFFDF9] shadow-lg transition-transform duration-150 hover:scale-[1.03] active:scale-95 md:bottom-6 md:right-6"
        >
          <Bot className="h-4 w-4" strokeWidth={1.85} />
          <span>Pleriva AI</span>
        </button>
      )}

      {/* Floating Chat Drawer / Panel */}
      {open && (
        <section
          aria-label="Panel Pleriva AI"
          className={cn(
            'fixed bottom-24 right-4 z-50 flex h-[min(70vh,560px)] max-h-[calc(100dvh-8rem)] w-[calc(100vw-2rem)] max-w-md flex-col overflow-hidden rounded-xl border border-subtle bg-elevated shadow-2xl transition-all duration-200 md:bottom-6 md:right-6',
            'animate-in fade-in-0 slide-in-from-bottom-3',
          )}
        >
          {/* Header */}
          <div className="flex items-center justify-between border-b border-subtle bg-surface px-4 py-3">
            <div className="flex items-center gap-2.5">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-burgundy text-[#FFFDF9]">
                <Bot className="h-4 w-4" strokeWidth={1.85} />
              </div>
              <div>
                <p className="text-sm font-semibold text-ink">Pleriva AI</p>
                <p className="text-[11px] text-ink-secondary">
                  Terhubung langsung ke jadwal &amp; tugasmu
                </p>
              </div>
            </div>

            <div className="flex items-center gap-1">
              {messages.length > 0 && (
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  className="h-8 w-8"
                  onClick={() => setMessages([])}
                  aria-label="Mulai percakapan baru"
                >
                  <RotateCcw className="h-3.5 w-3.5" strokeWidth={1.75} />
                </Button>
              )}
              <Button
                type="button"
                size="icon"
                variant="ghost"
                className="h-8 w-8"
                onClick={() => setOpen(false)}
                aria-label="Tutup Pleriva AI"
              >
                <X className="h-4 w-4" strokeWidth={1.75} />
              </Button>
            </div>
          </div>

          {/* Messages Area */}
          <div className="flex-1 space-y-3 overflow-y-auto p-4">
            {messages.length === 0 ? (
              <div className="space-y-3 py-2">
                <div className="rounded-lg border border-subtle bg-canvas/60 p-3 text-xs leading-relaxed text-ink-secondary">
                  Halo, ada yang ingin ditanyakan atau dirapikan? Saya dapat membaca jadwal kuliah, tugas aktif, agenda organisasi, dan kebiasaanmu secara real-time.
                </div>

                <div className="space-y-1.5">
                  <p className="text-[11px] font-semibold uppercase tracking-wider text-ink-secondary">
                    Saran Cepat
                  </p>
                  <div className="flex flex-wrap gap-1.5">
                    {QUICK_SUGGESTIONS.map((item) => (
                      <button
                        key={item.label}
                        type="button"
                        onClick={() =>
                          handleQuickPrompt(item.prompt, item.label.includes('Coding'))
                        }
                        className="rounded-full border border-subtle bg-surface px-3 py-1.5 text-xs font-medium text-ink transition-colors hover:border-burgundy/50 hover:bg-canvas"
                      >
                        {item.label}
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            ) : (
              messages.map((msg) => {
                const isUser = msg.role === 'user';
                return (
                  <div
                    key={msg.id}
                    className={cn(
                      'flex flex-col gap-1',
                      isUser ? 'items-end' : 'items-start',
                    )}
                  >
                    <div
                      className={cn(
                        'max-w-[92%] rounded-xl px-3.5 py-2.5',
                        isUser
                          ? 'bg-burgundy text-sm text-[#FFFDF9]'
                          : 'border border-subtle bg-surface text-ink',
                      )}
                    >
                      {isUser ? (
                        <p className="whitespace-pre-wrap text-[13px] leading-relaxed">
                          {msg.content}
                        </p>
                      ) : (
                        <MarkdownMessage content={msg.content} />
                      )}
                    </div>

                    {!isUser && (
                      <div className="flex items-center gap-2 px-1">
                        {msg.sourceTier && (
                          <Badge variant="outline" className="font-mono text-[10px]">
                            {msg.sourceTier}
                          </Badge>
                        )}
                        <button
                          type="button"
                          onClick={() => void handleCopyFullMessage(msg)}
                          className="inline-flex items-center gap-1 text-[11px] text-ink-secondary hover:text-ink"
                        >
                          {copiedId === msg.id ? (
                            <Check className="h-3 w-3 text-sage" />
                          ) : (
                            <Copy className="h-3 w-3" />
                          )}
                          <span>{copiedId === msg.id ? 'Tersalin' : 'Salin Pesan'}</span>
                        </button>
                      </div>
                    )}
                  </div>
                );
              })
            )}

            {aiChat.isPending && (
              <div className="flex items-center gap-2 rounded-lg border border-subtle bg-surface px-3 py-2 text-xs text-ink-secondary">
                <span className="h-2 w-2 animate-pulse rounded-full bg-burgundy" />
                <span>Pleriva AI sedang menyusun jawaban...</span>
              </div>
            )}
            <div ref={scrollEndRef} />
          </div>

          {/* Quick Chips Row while chatting */}
          {messages.length > 0 && (
            <div className="flex gap-1.5 overflow-x-auto border-t border-subtle bg-canvas/50 px-3 py-1.5">
              {QUICK_SUGGESTIONS.map((item) => (
                <button
                  key={item.label}
                  type="button"
                  disabled={aiChat.isPending}
                  onClick={() =>
                    handleQuickPrompt(item.prompt, item.label.includes('Coding'))
                  }
                  className="shrink-0 rounded-full border border-subtle bg-surface px-2.5 py-0.5 text-[11px] font-medium text-ink-secondary transition-colors hover:text-ink"
                >
                  {item.label}
                </button>
              ))}
            </div>
          )}

          {/* Input Composer */}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void sendMessage(input);
            }}
            className="flex items-end gap-2 border-t border-subtle bg-surface p-3"
          >
            <Textarea
              rows={2}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && !e.shiftKey) {
                  e.preventDefault();
                  void sendMessage(input);
                }
              }}
              placeholder="Tulis pertanyaan atau tempel kode..."
              className="min-h-[44px] resize-none text-xs"
            />
            <Button
              type="submit"
              size="icon"
              disabled={!input.trim() || aiChat.isPending}
              aria-label="Kirim pesan"
              className="h-10 w-10 shrink-0"
            >
              <Send className="h-4 w-4" strokeWidth={1.75} />
            </Button>
          </form>
        </section>
      )}
    </>
  );
}
