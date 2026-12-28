import * as React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ThemeProvider, useTheme } from '@/components/common/ThemeProvider';
import { TopProgressLine } from '@/components/common/TopProgressLine';
import { Toaster } from '@/components/ui/sonner';
import { useAuthMe } from '@/lib/api/auth';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      staleTime: 30_000,
    },
  },
});

function ThemeSync() {
  const { data } = useAuthMe();
  const { setTheme } = useTheme();
  const syncedRef = React.useRef<string | null>(null);

  React.useEffect(() => {
    const prefTheme = data?.preferences?.theme;
    if (prefTheme && syncedRef.current !== prefTheme) {
      syncedRef.current = prefTheme;
      setTheme(prefTheme);
    }
  }, [data?.preferences?.theme, setTheme]);

  return null;
}

export function AppProviders({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <TopProgressLine />
        <ThemeSync />
        {children}
        <Toaster position="bottom-right" richColors={false} />
      </ThemeProvider>
    </QueryClientProvider>
  );
}
