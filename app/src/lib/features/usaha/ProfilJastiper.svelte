<script lang="ts">
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import PilihanGanda from '#lib/ui/PilihanGanda.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Category, JastiperProfile } from './types';

  interface Props {
    profile: JastiperProfile | null;
    homeCityCode: string;
    homeCityName: string;
    categories: Category[];
    errors: Record<string, string>;
  }

  const MAX_BIO_LENGTH = 500;
  let { profile, homeCityCode, homeCityName, categories, errors }: Props = $props();
</script>

<form method="POST" action="?/jastiper" class="flex flex-col gap-4">
  <input type="hidden" name="home_city_code" value={profile?.home_city_code || homeCityCode} />
  {#each profile?.frequent_city_codes ?? [] as code (code)}
    <input type="hidden" name="frequent_city_codes" value={code} />
  {/each}
  <p class="text-kecil">
    Kota domisili: <strong>{homeCityName}</strong>. Ganti lewat profil dasar.
  </p>
  <PilihanGanda
    legend="Kategori barang yang biasa dibelikan"
    name="categories"
    options={categories.map((category) => ({ value: category.code, label: category.name }))}
    selected={profile?.categories ?? []}
    error={errors.categories}
  />
  <IsianPanjang
    label="Bio singkat"
    name="bio"
    maxlength={MAX_BIO_LENGTH}
    value={profile?.bio ?? ''}
    error={errors.bio}
  />
  <Tombol type="submit" variant="garis">Simpan profil jastiper</Tombol>
</form>
