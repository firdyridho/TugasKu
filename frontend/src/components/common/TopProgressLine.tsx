import * as React from 'react';

type Listener = (active: boolean) => void;

let activeRequests = 0;
const listeners = new Set<Listener>();

export const topProgressTracker = {
  start() {
    activeRequests += 1;
    listeners.forEach((fn) => fn(activeRequests > 0));
  },
  done() {
    activeRequests = Math.max(0, activeRequests - 1);
    listeners.forEach((fn) => fn(activeRequests > 0));
  },
  subscribe(fn: Listener) {
    listeners.add(fn);
    return () => {
      listeners.delete(fn);
    };
  },
};

export function TopProgressLine() {
  const [visible, setVisible] = React.useState(false);

  React.useEffect(() => {
    return topProgressTracker.subscribe(setVisible);
  }, []);

  return (
    <div
      aria-hidden="true"
      className={`pointer-events-none fixed left-0 right-0 top-0 z-[100] h-[3px] overflow-hidden transition-opacity duration-150 ${
        visible ? 'opacity-100' : 'opacity-0'
      }`}
    >
      <div className="h-full w-2/3 animate-pulse bg-burgundy" />
    </div>
  );
}
