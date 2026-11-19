import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { Product } from '#lib/features/titip/types.ts';
import type { Category } from '#lib/features/usaha/types.ts';
import { choiceField, searchField } from './fields';
import { PRODUCT_STATE } from './labels';
import { productStateOf } from './saring';
import type { EmptyState, FilterField, ListView } from './types';

export const PRODUCT_FILTERS = ['q', 'keadaan', 'kategori'] as const;

const NO_PRICE = 'Belum diatur';

function productStateText(product: Product): string {
  const perishable = product.is_perishable ? ', mudah basi' : '';
  return `${PRODUCT_STATE[productStateOf(product)]}${perishable}`;
}

export const PRODUCT_VIEW: ListView<Product> = {
  caption: 'Daftar Produk',
  noun: 'produk',
  thumbnailIcon: 'kotak',
  columns: [
    { key: 'produk', label: 'Produk' },
    { key: 'sku', label: 'SKU' },
    { key: 'kategori', label: 'Kategori' },
    { key: 'harga', label: 'Harga jual', isNumeric: true },
    { key: 'keadaan', label: 'Keadaan' },
  ],
  rowOf: (product) => ({
    key: product.id,
    href: `/app/produk/${product.id}`,
    imageFileID: product.photo_file_id,
    cells: {
      produk: product.name,
      sku: product.sku,
      kategori: product.category_name,
      harga:
        product.suggested_retail_price === null
          ? NO_PRICE
          : formatRupiah(product.suggested_retail_price),
      keadaan: productStateText(product),
    },
    sortValues: { harga: product.suggested_retail_price ?? -1 },
  }),
};

export function productFields(categories: Category[]): FilterField[] {
  return [
    searchField('Cari nama atau SKU'),
    choiceField({
      name: 'keadaan',
      label: 'Keadaan',
      placeholder: 'Semua keadaan',
      labels: PRODUCT_STATE,
    }),
    choiceField({
      name: 'kategori',
      label: 'Kategori',
      placeholder: 'Semua kategori',
      labels: Object.fromEntries(categories.map((category) => [category.code, category.name])),
    }),
  ];
}

export const PRODUCT_EMPTY: EmptyState = {
  message: 'Belum ada produk. Tambahkan produk pertama Anda.',
  illustration: 'IL-02',
  action: { label: 'Tambah produk', href: '/app/produk/baru' },
};
