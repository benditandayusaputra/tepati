import { describe, expect, it } from 'vitest';
import { unzipStored } from '#lib/testing/unzip.ts';
import { isBalancedXml } from '#lib/testing/xml.ts';
import { safeText, sheetName, toXlsx, type Sheet, type SheetCell } from './xlsx';

const HEADING_STYLE_INDEX = 12;
const LONG_NAME_LENGTH = 40;
const MAX_SHEET_NAME = 31;
const SIX_PARTS = [
  '[Content_Types].xml',
  '_rels/.rels',
  'xl/workbook.xml',
  'xl/_rels/workbook.xml.rels',
  'xl/styles.xml',
  'xl/worksheets/sheet1.xml',
];

function sheetOf(rows: SheetCell[][], extra: Partial<Sheet> = {}): Sheet {
  return { name: 'Penjualan', columnWidths: [18, 12], frozenRows: 0, rows, ...extra };
}

function partsOf(...sheets: Sheet[]): Map<string, string> {
  return unzipStored(toXlsx({ sheets }));
}

function firstSheetXml(rows: SheetCell[][], extra: Partial<Sheet> = {}): string {
  return partsOf(sheetOf(rows, extra)).get('xl/worksheets/sheet1.xml') ?? '';
}

describe('FR-RPT-12 bagian buku kerja Excel', () => {
  it('satu lembar berisi enam bagian', () => {
    expect([...partsOf(sheetOf([])).keys()].sort()).toEqual([...SIX_PARTS].sort());
  });

  it('buku kerja berisi semua lembar dan hubungan', () => {
    const parts = partsOf(sheetOf([]), sheetOf([], { name: 'Setoran' }));
    expect(parts.has('xl/worksheets/sheet2.xml')).toBe(true);
    expect(parts.get('[Content_Types].xml')?.match(/worksheet\+xml/g)).toHaveLength(2);
    expect(parts.get('xl/workbook.xml')?.match(/<sheet /g)).toHaveLength(2);
    expect(parts.get('xl/workbook.xml')).toContain('name="Setoran" sheetId="2" r:id="rId2"');
    const relations = parts.get('xl/_rels/workbook.xml.rels') ?? '';
    expect(relations).toContain('Id="rId2" Type="http://schemas.openxmlformats.org/');
    expect(relations).toMatch(/Id="rId3" Type="[^"]*\/styles" Target="styles.xml"/);
  });

  it('setiap bagian berupa XML seimbang', () => {
    const rows = [[{ value: 'Roti <manis> & "gurih"', style: 'text' as const }]];
    for (const text of partsOf(sheetOf(rows)).values()) {
      expect(isBalancedXml(text)).toBe(true);
    }
  });

  it('teks di-escape tanpa & < > mentah dan tanpa karakter kendali', () => {
    const xml = firstSheetXml([[{ value: 'Roti <manis> & "gurih"\u0001', style: 'text' }]]);
    expect(xml).toContain('Roti &lt;manis&gt; &amp; &quot;gurih&quot;</t>');
  });

  it('format rupiah tertulis di gaya', () => {
    const styles = partsOf(sheetOf([])).get('xl/styles.xml');
    expect(styles).toContain('formatCode="&quot;Rp&quot;#,##0;-&quot;Rp&quot;#,##0"');
  });
});

describe('FR-RPT-12 sel dan lembar Excel', () => {
  it('frozenRows 3 membekukan tiga baris dan 0 tanpa pane', () => {
    expect(firstSheetXml([], { frozenRows: 3 })).toContain(
      '<pane ySplit="3" topLeftCell="A4" activePane="bottomLeft" state="frozen"/>',
    );
    expect(firstSheetXml([], { frozenRows: 0 })).not.toContain('<pane');
  });

  it('gaya heading ditambahkan setelah dua belas gaya K-51', () => {
    const xml = firstSheetXml([[{ value: 'Per mitra', style: 'heading' }]]);
    expect(xml).toContain(`s="${HEADING_STYLE_INDEX}"`);
    const styles = partsOf(sheetOf([])).get('xl/styles.xml');
    expect(styles?.match(/<xf /g)).toHaveLength(HEADING_STYLE_INDEX + 2);
  });

  it('angka dan persen ditulis sebagai sel angka', () => {
    const xml = firstSheetXml([
      [
        { value: 36000, style: 'rupiah' },
        { value: 0.0667, style: 'percent' },
      ],
    ]);
    expect(xml).toContain('<c r="A1" s="6"><v>36000</v></c>');
    expect(xml).toContain('<c r="B1" s="7"><v>0.0667</v></c>');
  });

  it('lebar kolom tertulis', () => {
    expect(firstSheetXml([])).toContain('<col min="1" max="1" width="18" customWidth="1"/>');
  });

  it('kolom ke-27 bernama AA', () => {
    const row = Array.from({ length: 27 }, () => ({ value: 1, style: 'integer' as const }));
    expect(firstSheetXml([row])).toContain('<c r="AA1"');
  });

  it('nama lembar di-escape', () => {
    const workbook = partsOf(sheetOf([], { name: 'Laba & Rugi' })).get('xl/workbook.xml');
    expect(workbook).toContain('name="Laba &amp; Rugi"');
  });
});

describe('BR-RPT-05 EC-68 sel teks aman dari rumus', () => {
  it.each([
    ['=HYPERLINK("https://contoh.invalid","klik")', '=HYPERLINK(&quot;https://contoh.invalid'],
    ['+62812', '+62812'],
    ['-1', '-1'],
    ['@cmd', '@cmd'],
    ['\tx', '\tx'],
    ['\rx', '&#13;x'],
  ])('EC-68 safeText memberi apostrof pada %j', (text, written) => {
    expect(safeText(text)).toBe(`'${text}`);
    const xml = firstSheetXml([[{ value: text, style: 'text' }]]);
    expect(xml).toContain(`<t xml:space="preserve">'${written}`);
    expect(xml).not.toContain('<f>');
  });

  it('BR-RPT-05 karakter kendali di depan tidak meloloskan rumus', () => {
    const xml = firstSheetXml([[{ value: '\u0001=1+1', style: 'text' }]]);
    expect(xml).toContain('<t xml:space="preserve">\'=1+1</t>');
  });

  it('BR-RPT-05 sel teks berawalan rumus tersimpan sebagai teks berapostrof', () => {
    const xml = firstSheetXml([[{ value: '=HYPERLINK("x","y")', style: 'text' }]]);
    expect(xml).toContain('t="inlineStr"><is><t xml:space="preserve">\'=HYPERLINK(&quot;x');
    expect(xml).not.toContain('<f>');
  });

  it('BR-RPT-05 tab dan carriage return tetap disimpan setelah apostrof', () => {
    const xml = firstSheetXml([
      [{ value: '\tx', style: 'text' }],
      [{ value: '\rx', style: 'text' }],
    ]);
    expect(xml).toContain('<t xml:space="preserve">\'\tx</t>');
    expect(xml).toContain('<t xml:space="preserve">\'&#13;x</t>');
  });

  it('angka negatif tetap sel angka', () => {
    expect(firstSheetXml([[{ value: -1, style: 'rupiah' }]])).toContain('<v>-1</v>');
  });

  it('teks biasa tidak berubah', () => {
    expect(safeText('Roti Manis')).toBe('Roti Manis');
    expect(safeText('a=b')).toBe('a=b');
  });
});

describe('FR-RPT-12 nama lembar Excel', () => {
  it('nama lembar dibersihkan dan dipotong 31 karakter', () => {
    expect(sheetName('a/b:c')).toBe('abc');
    expect(sheetName('[x]*?\\')).toBe('x');
    expect(sheetName('a'.repeat(LONG_NAME_LENGTH))).toHaveLength(MAX_SHEET_NAME);
    expect(sheetName('')).toBe('Lembar 1');
    expect(sheetName('', 2)).toBe('Lembar 2');
    expect(sheetName('\u0001')).toBe('Lembar 1');
  });
});
