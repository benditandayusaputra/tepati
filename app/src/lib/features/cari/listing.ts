import { percentLabel } from '#lib/domain/consignment.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { formatDateInZone, formatDateTimeInZone } from '#lib/domain/zones.ts';
import { HANDOVERS, RATING_SCALE, feeLabel, ratingValue } from '#lib/features/jastip/labels.ts';
import { PRICING_MODELS, STORE_KINDS } from '#lib/features/usaha/types.ts';
import { joinHref, whatsappHref } from './search';
import type {
  ConsignorListing,
  Listing,
  ListingAction,
  ListingFact,
  SessionListing,
  StoreListing,
} from './types';

export interface ListingContext {
  isSignedIn: boolean;
  categoryNames: Record<string, string>;
}

const MAX_BADGES = 3;

function namesOf(codes: string[], names: Record<string, string>): string[] {
  return codes.map((code) => names[code] ?? code);
}

function photosOf(photoIDs: string[] | null, logoID: string | null = null): string[] {
  return [...(photoIDs ?? []), ...(logoID ? [logoID] : [])];
}

function statusOf(isOwn: boolean, isPartner: boolean): string {
  if (isOwn) return 'Usaha Anda';
  return isPartner ? 'Sudah bermitra' : '';
}

function commissionOf(store: StoreListing): string {
  if (store.commission_min_bps === null || store.commission_max_bps === null) return 'Belum diisi';
  return `${percentLabel(store.commission_min_bps)} sampai ${percentLabel(store.commission_max_bps)}`;
}

function storeFacts(store: StoreListing, context: ListingContext): ListingFact[] {
  const facts = [
    { label: 'Komisi', value: commissionOf(store) },
    { label: 'Reputasi bayar', value: store.reputation_label },
  ];
  if (store.accepted_models.length > 0) {
    facts.push({
      label: 'Model titip',
      value: namesOf(store.accepted_models, PRICING_MODELS).join(', '),
    });
  }
  if (store.categories.length > 0) {
    facts.push({
      label: 'Menerima',
      value: namesOf(store.categories, context.categoryNames).join(', '),
    });
  }
  return facts;
}

function storeActions(store: StoreListing, context: ListingContext): ListingAction[] {
  const proposal = `/app/ajuan/baru?toko=${store.id}&nama=${encodeURIComponent(store.name)}`;
  const profile = { label: 'Lihat profil toko', href: `/t/${store.slug}`, isPrimary: false };
  if (store.is_own || store.is_partner) return [profile];
  const message = `Halo ${store.name}, saya melihat toko Anda di Tepati dan ingin menitipkan produk.`;
  return [
    { label: 'Ajukan kerja sama', href: joinHref(proposal, context.isSignedIn), isPrimary: true },
    {
      label: 'Tanya lewat WhatsApp',
      href: whatsappHref(store.whatsapp, message),
      isPrimary: false,
    },
    profile,
  ];
}

export function storeListingOf(store: StoreListing, context: ListingContext): Listing {
  return {
    id: store.id,
    kind: 'toko',
    title: store.name,
    subtitle: `${STORE_KINDS[store.store_kind] ?? 'Toko'}, ${store.city_name}`,
    photoIDs: photosOf(store.photo_file_ids, store.logo_file_id),
    location: store.location,
    distanceLabel: store.distance_label,
    badges: [
      ...(store.match ? [`${store.match.label} ${store.match.score}`] : []),
      ...namesOf(store.categories, context.categoryNames),
    ].slice(0, MAX_BADGES),
    description: store.description,
    facts: storeFacts(store, context),
    actions: storeActions(store, context),
    status: statusOf(store.is_own, store.is_partner),
  };
}

function priceRangeOf(consignor: ConsignorListing): string {
  if (consignor.price_max === 0) return 'Belum diisi';
  if (consignor.price_min === consignor.price_max) return formatRupiah(consignor.price_min);
  return `${formatRupiah(consignor.price_min)} sampai ${formatRupiah(consignor.price_max)}`;
}

function consignorBadges(consignor: ConsignorListing): string[] {
  return [
    ...(consignor.has_halal_certificate ? ['Halal'] : []),
    ...(consignor.has_distribution_permit ? ['Izin edar'] : []),
    ...(consignor.can_send_samples ? ['Bisa kirim sampel'] : []),
  ];
}

function consignorActions(consignor: ConsignorListing, context: ListingContext): ListingAction[] {
  const profile = { label: 'Lihat profil penitip', href: `/u/${consignor.slug}`, isPrimary: false };
  if (consignor.is_own || consignor.is_partner) return [profile];
  const message = `Halo ${consignor.name}, saya melihat produk Anda di Tepati dan ingin bekerja sama.`;
  const invite = context.isSignedIn
    ? whatsappHref(consignor.whatsapp, message)
    : joinHref(`/u/${consignor.slug}`, false);
  return [{ label: 'Ajak kerja sama', href: invite, isPrimary: true }, profile];
}

export function consignorListingOf(consignor: ConsignorListing, context: ListingContext): Listing {
  return {
    id: consignor.id,
    kind: 'penitip',
    title: consignor.name,
    subtitle: `Penitip, ${consignor.city_name}`,
    photoIDs: photosOf(consignor.photo_file_ids, consignor.logo_file_id),
    location: consignor.location,
    distanceLabel: consignor.distance_label,
    badges: consignorBadges(consignor).slice(0, MAX_BADGES),
    description: consignor.description,
    facts: [
      { label: 'Produk', value: `${consignor.product_count} produk` },
      { label: 'Contoh produk', value: consignor.product_names.join(', ') || 'Belum ada' },
      { label: 'Harga jual saran', value: priceRangeOf(consignor) },
      {
        label: 'Kategori',
        value: namesOf(consignor.categories, context.categoryNames).join(', ') || 'Belum ada',
      },
    ],
    actions: consignorActions(consignor, context),
    status: statusOf(consignor.is_own, consignor.is_partner),
  };
}

function sessionFacts(session: SessionListing): ListingFact[] {
  const facts = [
    { label: 'Batas pesan', value: formatDateTimeInZone(session.order_deadline, session.timezone) },
    { label: 'Belanja', value: formatDateInZone(session.shop_start, session.timezone) },
    {
      label: 'Tiba',
      value: `${formatDateInZone(session.arrive_from, session.timezone)} sampai ${formatDateInZone(session.arrive_to, session.timezone)}`,
    },
    { label: 'Upah jasa', value: feeLabel(session) },
    { label: 'Sisa kuota', value: `${session.orders_left} pesanan` },
    { label: 'Sisa batas dana titipan', value: formatRupiah(session.trust_left) },
  ];
  if (session.rating) {
    const average = ratingValue(session.rating.average_tenths);
    facts.push({
      label: 'Rating',
      value: `${average} dari ${RATING_SCALE}, ${session.rating.count} ulasan`,
    });
  }
  return facts;
}

export function sessionListingOf(session: SessionListing, context: ListingContext): Listing {
  return {
    id: session.id,
    kind: 'jastip',
    title: session.title,
    subtitle: `Oleh ${session.jastiper_name}, ${session.city_name}. Kode ${session.code}`,
    photoIDs: photosOf(session.photo_file_ids),
    location: session.location,
    distanceLabel: session.distance_label,
    badges: [
      `Tingkat ${session.tier}`,
      HANDOVERS[session.handover] ?? session.handover,
      ...(session.schemes.includes('DEPOSIT') ? ['Bisa DP'] : []),
    ],
    description: session.description,
    facts: sessionFacts(session),
    actions: [
      {
        label: 'Pesan lewat sesi ini',
        href: joinHref(`/jastip/${session.code}`, context.isSignedIn),
        isPrimary: true,
      },
      { label: 'Lihat profil jastiper', href: `/j/${session.jastiper_slug}`, isPrimary: false },
    ],
    status: '',
  };
}
