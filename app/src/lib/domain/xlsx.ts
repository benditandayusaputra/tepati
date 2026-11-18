import { zipStored } from './zip';

export type CellStyle =
  | 'plain'
  | 'title'
  | 'note'
  | 'header'
  | 'text'
  | 'integer'
  | 'rupiah'
  | 'percent'
  | 'totalText'
  | 'totalInteger'
  | 'totalRupiah'
  | 'totalPercent'
  | 'heading';

export interface SheetCell {
  value: string | number;
  style: CellStyle;
}

export interface Sheet {
  name: string;
  columnWidths: number[];
  frozenRows: number;
  rows: SheetCell[][];
}

export interface Workbook {
  sheets: Sheet[];
}

export const XLSX_TYPE = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';

const MAX_SHEET_NAME = 31;
const FORMULA_STARTS = ['=', '+', '-', '@', '\t', '\r'];
const SHEET_NAME_FORBIDDEN = /[[\]:*?/\\]/g;
const XML_FORBIDDEN = /[^\t\n\r\u0020-\uFFFD\u{10000}-\u{10FFFF}]/gu;
const XML_ENTITIES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  '\r': '&#13;',
};
const ALPHABET_SIZE = 26;
const FIRST_LETTER = 'A'.charCodeAt(0);

const XML_DECLARATION = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>\n';
const MAIN_NS = 'http://schemas.openxmlformats.org/spreadsheetml/2006/main';
const RELATIONSHIP_NS = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships';
const PACKAGE_RELATIONSHIP_NS = 'http://schemas.openxmlformats.org/package/2006/relationships';
const CONTENT_TYPES_NS = 'http://schemas.openxmlformats.org/package/2006/content-types';
const OFFICE_TYPE = 'application/vnd.openxmlformats-officedocument.spreadsheetml';

export function safeText(text: string): string {
  return FORMULA_STARTS.some((start) => text.startsWith(start)) ? `'${text}` : text;
}

export function sheetName(name: string, position = 1): string {
  const allowed = name.replace(XML_FORBIDDEN, '').replace(SHEET_NAME_FORBIDDEN, '');
  const cleaned = Array.from(allowed).slice(0, MAX_SHEET_NAME);
  return cleaned.length > 0 ? cleaned.join('') : `Lembar ${position}`;
}

function escapeXml(text: string): string {
  return text.replace(XML_FORBIDDEN, '').replace(/[&<>"\r]/g, (match) => XML_ENTITIES[match]!);
}

export function toXlsx(workbook: Workbook): Uint8Array<ArrayBuffer> {
  const encoder = new TextEncoder();
  const parts: [string, string][] = [
    ['[Content_Types].xml', contentTypesXml(workbook.sheets.length)],
    ['_rels/.rels', rootRelationshipsXml()],
    ['xl/workbook.xml', workbookXml(workbook.sheets)],
    ['xl/_rels/workbook.xml.rels', workbookRelationshipsXml(workbook.sheets.length)],
    ['xl/styles.xml', stylesXml()],
    ...workbook.sheets.map((sheet, index): [string, string] => [
      `xl/worksheets/sheet${index + 1}.xml`,
      worksheetXml(sheet),
    ]),
  ];
  return zipStored(
    parts.map(([name, xml]) => ({ name, data: encoder.encode(XML_DECLARATION + xml) })),
  );
}

function sheetNumbers(count: number): number[] {
  return Array.from({ length: count }, (_, index) => index + 1);
}

function contentTypesXml(sheetCount: number): string {
  const sheets = sheetNumbers(sheetCount)
    .map(
      (number) =>
        `<Override PartName="/xl/worksheets/sheet${number}.xml" ContentType="${OFFICE_TYPE}.worksheet+xml"/>`,
    )
    .join('');
  return (
    `<Types xmlns="${CONTENT_TYPES_NS}">` +
    '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>' +
    '<Default Extension="xml" ContentType="application/xml"/>' +
    `<Override PartName="/xl/workbook.xml" ContentType="${OFFICE_TYPE}.sheet.main+xml"/>` +
    `<Override PartName="/xl/styles.xml" ContentType="${OFFICE_TYPE}.styles+xml"/>` +
    `${sheets}</Types>`
  );
}

function relationship(id: number, type: string, target: string): string {
  return `<Relationship Id="rId${id}" Type="${RELATIONSHIP_NS}/${type}" Target="${target}"/>`;
}

function rootRelationshipsXml(): string {
  const workbook = relationship(1, 'officeDocument', 'xl/workbook.xml');
  return `<Relationships xmlns="${PACKAGE_RELATIONSHIP_NS}">${workbook}</Relationships>`;
}

function workbookRelationshipsXml(sheetCount: number): string {
  const sheets = sheetNumbers(sheetCount)
    .map((number) => relationship(number, 'worksheet', `worksheets/sheet${number}.xml`))
    .join('');
  const styles = relationship(sheetCount + 1, 'styles', 'styles.xml');
  return `<Relationships xmlns="${PACKAGE_RELATIONSHIP_NS}">${sheets}${styles}</Relationships>`;
}

function workbookXml(sheets: Sheet[]): string {
  const entries = sheets
    .map((sheet, index) => {
      const name = escapeXml(sheetName(sheet.name, index + 1));
      return `<sheet name="${name}" sheetId="${index + 1}" r:id="rId${index + 1}"/>`;
    })
    .join('');
  return `<workbook xmlns="${MAIN_NS}" xmlns:r="${RELATIONSHIP_NS}"><sheets>${entries}</sheets></workbook>`;
}

function worksheetXml(sheet: Sheet): string {
  const rows = sheet.rows.map((cells, index) => rowXml(cells, index + 1)).join('');
  return (
    `<worksheet xmlns="${MAIN_NS}" xmlns:r="${RELATIONSHIP_NS}">` +
    `<sheetViews><sheetView workbookViewId="0">${paneXml(sheet.frozenRows)}</sheetView></sheetViews>` +
    `${columnsXml(sheet.columnWidths)}<sheetData>${rows}</sheetData></worksheet>`
  );
}

function paneXml(frozenRows: number): string {
  if (frozenRows <= 0) return '';
  return `<pane ySplit="${frozenRows}" topLeftCell="A${frozenRows + 1}" activePane="bottomLeft" state="frozen"/>`;
}

function columnsXml(widths: number[]): string {
  if (widths.length === 0) return '';
  const columns = widths
    .map(
      (width, index) =>
        `<col min="${index + 1}" max="${index + 1}" width="${width}" customWidth="1"/>`,
    )
    .join('');
  return `<cols>${columns}</cols>`;
}

function rowXml(cells: SheetCell[], rowNumber: number): string {
  const content = cells
    .map((cell, index) => cellXml(cell, `${columnName(index)}${rowNumber}`))
    .join('');
  return `<row r="${rowNumber}">${content}</row>`;
}

function cellXml(cell: SheetCell, reference: string): string {
  const attributes = `r="${reference}" s="${styleIndex(cell.style)}"`;
  if (typeof cell.value === 'number') {
    return Number.isFinite(cell.value)
      ? `<c ${attributes}><v>${cell.value}</v></c>`
      : `<c ${attributes}/>`;
  }
  if (cell.value === '') return `<c ${attributes}/>`;
  const text = escapeXml(safeText(cell.value.replace(XML_FORBIDDEN, '')));
  return `<c ${attributes} t="inlineStr"><is><t xml:space="preserve">${text}</t></is></c>`;
}

function columnName(index: number): string {
  let name = '';
  for (let rest = index + 1; rest > 0; rest = Math.floor((rest - 1) / ALPHABET_SIZE)) {
    name = String.fromCharCode(FIRST_LETTER + ((rest - 1) % ALPHABET_SIZE)) + name;
  }
  return name;
}

const HEADER_FILL = 'FF1F4BB5';
const HEADER_TEXT = 'FFFFFFFF';
const TOTAL_FILL = 'FFE3EBFB';
const TITLE_TEXT = 'FF142446';
const NOTE_TEXT = 'FF4E5872';
const BORDER = 'FFD8DEE9';
const FONT_NAME = 'Calibri';
const BODY_SIZE = 11;
const HEADING_SIZE = 12;
const TITLE_SIZE = 14;
const GENERAL_FORMAT = 0;
const INTEGER_FORMAT = 3;
const PERCENT_FORMAT = 10;
const RUPIAH_FORMAT = 164;
const RUPIAH_CODE = '"Rp"#,##0;-"Rp"#,##0';

interface FontSpec {
  size: number;
  color: string;
  isBold: boolean;
}

const FONTS = {
  body: { size: BODY_SIZE, color: TITLE_TEXT, isBold: false },
  title: { size: TITLE_SIZE, color: TITLE_TEXT, isBold: true },
  note: { size: BODY_SIZE, color: NOTE_TEXT, isBold: false },
  header: { size: BODY_SIZE, color: HEADER_TEXT, isBold: true },
  total: { size: BODY_SIZE, color: TITLE_TEXT, isBold: true },
  heading: { size: HEADING_SIZE, color: TITLE_TEXT, isBold: true },
} satisfies Record<string, FontSpec>;

const FILLS = {
  none: '<fill><patternFill patternType="none"/></fill>',
  gray: '<fill><patternFill patternType="gray125"/></fill>',
  header: solidFill(HEADER_FILL),
  total: solidFill(TOTAL_FILL),
};

const BORDERS = {
  none: '<border><left/><right/><top/><bottom/><diagonal/></border>',
  thin: thinBorder(),
};

interface CellFormat {
  font: keyof typeof FONTS;
  fill: keyof typeof FILLS;
  border: keyof typeof BORDERS;
  numberFormat: number;
}

const CELL_FORMATS: Record<CellStyle, CellFormat> = {
  plain: { font: 'body', fill: 'none', border: 'none', numberFormat: GENERAL_FORMAT },
  title: { font: 'title', fill: 'none', border: 'none', numberFormat: GENERAL_FORMAT },
  note: { font: 'note', fill: 'none', border: 'none', numberFormat: GENERAL_FORMAT },
  header: { font: 'header', fill: 'header', border: 'thin', numberFormat: GENERAL_FORMAT },
  text: { font: 'body', fill: 'none', border: 'thin', numberFormat: GENERAL_FORMAT },
  integer: { font: 'body', fill: 'none', border: 'thin', numberFormat: INTEGER_FORMAT },
  rupiah: { font: 'body', fill: 'none', border: 'thin', numberFormat: RUPIAH_FORMAT },
  percent: { font: 'body', fill: 'none', border: 'thin', numberFormat: PERCENT_FORMAT },
  totalText: { font: 'total', fill: 'total', border: 'thin', numberFormat: GENERAL_FORMAT },
  totalInteger: { font: 'total', fill: 'total', border: 'thin', numberFormat: INTEGER_FORMAT },
  totalRupiah: { font: 'total', fill: 'total', border: 'thin', numberFormat: RUPIAH_FORMAT },
  totalPercent: { font: 'total', fill: 'total', border: 'thin', numberFormat: PERCENT_FORMAT },
  heading: { font: 'heading', fill: 'none', border: 'none', numberFormat: GENERAL_FORMAT },
};

const STYLE_ORDER = Object.keys(CELL_FORMATS);

function styleIndex(style: CellStyle): number {
  return STYLE_ORDER.indexOf(style);
}

function solidFill(color: string): string {
  return `<fill><patternFill patternType="solid"><fgColor rgb="${color}"/></patternFill></fill>`;
}

function thinBorder(): string {
  const side = (name: string) => `<${name} style="thin"><color rgb="${BORDER}"/></${name}>`;
  return `<border>${['left', 'right', 'top', 'bottom'].map(side).join('')}<diagonal/></border>`;
}

function fontXml(font: FontSpec): string {
  const bold = font.isBold ? '<b/>' : '';
  return `<font>${bold}<sz val="${font.size}"/><color rgb="${font.color}"/><name val="${FONT_NAME}"/></font>`;
}

function formatXml(cell: CellFormat): string {
  const font = Object.keys(FONTS).indexOf(cell.font);
  const fill = Object.keys(FILLS).indexOf(cell.fill);
  const border = Object.keys(BORDERS).indexOf(cell.border);
  return (
    `<xf numFmtId="${cell.numberFormat}" fontId="${font}" fillId="${fill}" borderId="${border}" xfId="0"` +
    ' applyNumberFormat="1" applyFont="1" applyFill="1" applyBorder="1"/>'
  );
}

function listXml(tag: string, items: string[]): string {
  return `<${tag} count="${items.length}">${items.join('')}</${tag}>`;
}

function stylesXml(): string {
  const rupiah = `<numFmt numFmtId="${RUPIAH_FORMAT}" formatCode="${escapeXml(RUPIAH_CODE)}"/>`;
  return (
    `<styleSheet xmlns="${MAIN_NS}"><numFmts count="1">${rupiah}</numFmts>` +
    listXml('fonts', Object.values(FONTS).map(fontXml)) +
    listXml('fills', Object.values(FILLS)) +
    listXml('borders', Object.values(BORDERS)) +
    '<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>' +
    listXml('cellXfs', Object.values(CELL_FORMATS).map(formatXml)) +
    '<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>'
  );
}
