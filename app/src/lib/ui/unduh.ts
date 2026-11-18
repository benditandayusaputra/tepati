import { toXlsx, XLSX_TYPE, type Workbook } from '#lib/domain/xlsx.ts';

export function downloadXlsx(fileName: string, workbook: Workbook): void {
  const url = URL.createObjectURL(new Blob([toXlsx(workbook)], { type: XLSX_TYPE }));
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url));
}
