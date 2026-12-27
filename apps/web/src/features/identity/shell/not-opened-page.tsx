import { uk } from '@/i18n/uk';

// What the admin sees before the association is opened on the server.
export function NotOpenedPage() {
  return (
    <div className="mx-auto max-w-md space-y-3 px-4 py-24 text-center">
      <h1 className="text-2xl font-semibold">{uk.association.notOpened}</h1>
      <p className="text-sm text-muted-foreground">{uk.association.notOpenedHint}</p>
    </div>
  );
}
