// The original a sample or a layout was made from (AC-134): opened as documents are, removed with the form's save.
import { getDownloadFileUrl } from '@/api/gen/endpoints/governance/governance';
import type { FileRef } from '@/api/gen/model';
import { Button } from '@/components/ui/button';
import { uk } from '@/i18n/uk';

const t = uk.fromExample.original;

export function OriginalFile({
  associationId,
  file,
  removing,
  onRemove,
}: {
  associationId: string;
  file: FileRef;
  // With onRemove: whether the next save drops it.
  removing?: boolean;
  onRemove?: (removing: boolean) => void;
}) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
      <p className="min-w-0 break-words">
        {t.label}:{' '}
        <a href={getDownloadFileUrl(associationId, file.id)} className="break-all underline underline-offset-2">
          {file.original_name}
        </a>
      </p>
      {onRemove && (
        <Button type="button" variant="outline" onClick={() => onRemove(!removing)}>
          {removing ? t.keep : t.remove}
        </Button>
      )}
      <p role="status" className="w-full text-[13px] text-muted-foreground empty:sr-only">
        {removing ? t.removing : null}
      </p>
    </div>
  );
}
