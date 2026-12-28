import { Toaster as Sonner, type ToasterProps } from 'sonner';

const Toaster = ({ ...props }: ToasterProps) => {
  return (
    <Sonner
      className="toaster group"
      toastOptions={{
        classNames: {
          toast:
            'group toast bg-elevated text-ink border border-subtle shadow-lg rounded-md font-sans',
          description: 'text-ink-secondary',
          actionButton: 'bg-burgundy text-[#FFFDF9]',
          cancelButton: 'bg-canvas text-ink-secondary',
        },
      }}
      {...props}
    />
  );
};

export { Toaster };
