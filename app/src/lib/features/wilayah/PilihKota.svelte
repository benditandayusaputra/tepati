<script lang="ts">
  import { requestApi } from '#lib/features/akun/client.ts';
  import type { Region } from '#lib/features/usaha/types.ts';
  import Pilihan from '#lib/ui/Pilihan.svelte';

  interface Props {
    provinces: Region[];
    provinceCode?: string;
    cityCode?: string;
    errors: Record<string, string>;
  }

  let {
    provinces,
    provinceCode = $bindable(''),
    cityCode = $bindable(''),
    errors,
  }: Props = $props();
  let cities: Region[] = $state([]);

  $effect(() => {
    void loadCities(provinceCode);
  });

  async function loadCities(code: string) {
    if (!code) {
      cities = [];
      return;
    }
    const result = await requestApi<Region[]>('GET', `/regions/provinces/${code}/cities`);
    cities = result.ok ? result.value : [];
    if (!cities.some((city) => city.code === cityCode)) cityCode = '';
  }

  const asOptions = (regions: Region[]) =>
    regions.map((region) => ({ value: region.code, label: region.name }));
</script>

<div class="grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-2">
  <Pilihan
    label="Provinsi"
    name="province_code"
    required
    placeholder="Pilih provinsi"
    options={asOptions(provinces)}
    bind:value={provinceCode}
    error={errors.province_code}
  />
  <Pilihan
    label="Kota atau kabupaten"
    name="city_code"
    required
    placeholder="Pilih kota"
    options={asOptions(cities)}
    bind:value={cityCode}
    error={errors.city_code}
  />
</div>
