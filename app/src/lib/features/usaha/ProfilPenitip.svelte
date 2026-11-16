<script lang="ts">
  import Isian from '#lib/ui/Isian.svelte';
  import PilihanGanda from '#lib/ui/PilihanGanda.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { asOptions, STORE_KINDS, WEEKDAYS, type ConsignorProfile } from './types';

  interface Props {
    profile: ConsignorProfile | null;
    errors: Record<string, string>;
  }

  let { profile, errors }: Props = $props();
  const weekdayOptions = WEEKDAYS.map((label, index) => ({ value: String(index), label }));
</script>

<form method="POST" action="?/consignor" class="flex flex-col gap-4">
  <Isian
    label="Jangkauan antar (km)"
    name="delivery_radius_km"
    type="number"
    min="1"
    max="100"
    value={profile?.delivery_radius_km ?? ''}
    error={errors.delivery_radius_km}
  />
  <PilihanGanda
    legend="Hari antar"
    name="delivery_weekdays"
    options={weekdayOptions}
    selected={(profile?.delivery_weekdays ?? []).map(String)}
    error={errors.delivery_weekdays}
  />
  <PilihanGanda
    legend="Jenis toko incaran"
    name="target_store_kinds"
    options={asOptions(STORE_KINDS)}
    selected={profile?.target_store_kinds ?? []}
    error={errors.target_store_kinds}
  />
  <p class="text-kecil text-tinta-redup">
    NIB, izin edar, dan sertifikat halal ditampilkan dengan keterangan "dinyatakan oleh pemilik".
  </p>
  <Isian label="NIB" name="nib" value={profile?.nib ?? ''} error={errors.nib} />
  <Isian
    label="Izin edar"
    name="distribution_permit"
    value={profile?.distribution_permit ?? ''}
    error={errors.distribution_permit}
  />
  <Isian
    label="Sertifikat halal"
    name="halal_certificate"
    value={profile?.halal_certificate ?? ''}
    error={errors.halal_certificate}
  />
  <label class="flex min-h-11 items-center gap-3 text-kecil">
    <input
      type="checkbox"
      name="can_send_samples"
      checked={profile?.can_send_samples ?? false}
      class="size-5 accent-karbon"
    />
    <span>Bisa mengirim contoh produk</span>
  </label>
  <Tombol type="submit" variant="garis">Simpan profil penitip</Tombol>
</form>
