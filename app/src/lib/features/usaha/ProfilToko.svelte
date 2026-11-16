<script lang="ts">
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import PilihanGanda from '#lib/ui/PilihanGanda.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import {
    asOptions,
    PRICING_MODELS,
    STORE_KINDS,
    type Category,
    type StoreProfile,
  } from './types';

  interface Props {
    profile: StoreProfile | null;
    categories: Category[];
    errors: Record<string, string>;
  }

  let { profile, categories, errors }: Props = $props();
  const percentOf = (basisPoints: number | null | undefined) =>
    basisPoints === null || basisPoints === undefined ? '' : String(basisPoints / 100);
</script>

<form method="POST" action="?/store" class="flex flex-col gap-4">
  <Pilihan
    label="Jenis toko"
    name="store_kind"
    required
    placeholder="Pilih jenis toko"
    options={asOptions(STORE_KINDS)}
    value={profile?.store_kind ?? ''}
    error={errors.store_kind}
  />
  <PilihanGanda
    legend="Model harga yang diterima"
    name="accepted_models"
    options={asOptions(PRICING_MODELS)}
    selected={profile?.accepted_models ?? []}
    error={errors.accepted_models}
  />
  <div class="grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-2">
    <Isian
      label="Komisi paling rendah (persen)"
      name="commission_min"
      type="number"
      min="0"
      max="50"
      step="0.5"
      value={percentOf(profile?.commission_min_bps)}
      error={errors.commission}
    />
    <Isian
      label="Komisi paling tinggi (persen)"
      name="commission_max"
      type="number"
      min="0"
      max="50"
      step="0.5"
      value={percentOf(profile?.commission_max_bps)}
    />
  </div>
  <PilihanGanda
    legend="Kategori yang diterima"
    name="accepted_category_codes"
    options={categories.map((category) => ({ value: category.code, label: category.name }))}
    selected={profile?.accepted_category_codes ?? []}
    error={errors.categories}
  />
  <IsianPanjang
    label="Syarat untuk penitip"
    name="consignor_requirements"
    maxlength={500}
    value={profile?.consignor_requirements ?? ''}
    error={errors.consignor_requirements}
  />
  <Tombol type="submit" variant="garis">Simpan profil toko</Tombol>
</form>
