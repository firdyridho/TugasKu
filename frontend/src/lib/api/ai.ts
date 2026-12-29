import { useMutation } from '@tanstack/react-query';
import { apiRequest } from './client';

export interface AiHistoryTurn {
  role: 'user' | 'assistant';
  content: string;
}

export interface AiChatBackendResponse {
  reply: string;
  source_tier: 'nvidia_primary' | 'nvidia_fallback' | 'rule_engine' | 'client_fallback';
  model_used?: string;
  need_client_ai: boolean;
  system_prompt?: string;
}

export interface AiChatResult {
  reply: string;
  sourceTier: string;
  modelUsed?: string;
}

export function stripClientThinkTags(raw: string): string {
  return raw
    .replace(/<think>[\s\S]*?<\/think>/gi, '')
    .replace(/<think>[\s\S]*$/gi, '')
    .trim();
}

async function callPollinationsFallback(
  systemPrompt: string,
  history: AiHistoryTurn[],
  message: string,
): Promise<string> {
  const messages = [
    { role: 'system', content: systemPrompt },
    ...history.slice(-6),
    { role: 'user', content: message },
  ];

  const response = await fetch('https://text.pollinations.ai/', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      messages,
      model: 'openai',
      private: true,
    }),
  });

  if (!response.ok) {
    throw new Error('Layanan asisten cadangan sedang sibuk. Coba sesaat lagi.');
  }

  const text = await response.text();
  const cleaned = stripClientThinkTags(text);
  if (!cleaned) {
    throw new Error('Respons asisten kosong.');
  }
  return cleaned;
}

export function useAiChat() {
  return useMutation({
    mutationFn: async ({
      message,
      history,
    }: {
      message: string;
      history: AiHistoryTurn[];
    }): Promise<AiChatResult> => {
      const trimmedHistory = history.slice(-6);
      const res = await apiRequest<AiChatBackendResponse>('/ai/chat', {
        method: 'POST',
        body: JSON.stringify({
          message,
          history: trimmedHistory,
        }),
      });

      if (res.need_client_ai && res.system_prompt) {
        const clientReply = await callPollinationsFallback(
          res.system_prompt,
          trimmedHistory,
          message,
        );
        return {
          reply: clientReply,
          sourceTier: 'client_fallback',
          modelUsed: 'pollinations/openai',
        };
      }

      return {
        reply: stripClientThinkTags(res.reply),
        sourceTier: res.source_tier,
        modelUsed: res.model_used,
      };
    },
  });
}
