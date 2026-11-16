<script lang="ts">
  import { requestApi } from '#lib/features/akun/client.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import type { Region } from './types';

  interface Props {
    provinces: Region[];
    values: Record<string, string>;
    errors: Record<string, string>;
  }

  let { provinces, values, errors }: Props = $props();
  const initialValue = (field: string) => values[field] ?? '';
  let provinceCode = $state(initialValue('province_code'));
  let cityCode = $state(initialValue('city_code'));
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

<Isian
  label="Nama usaha"
  name="name"
  required
  maxlength={60}
  value={values.name ?? ''}
  error={errors.name}
/>
<IsianPanjang
  label="Deskripsi singkat"
  name="description"
  maxlength={280}
  value={values.description ?? ''}
  error={errors.description}
/>
<Isian
  label="Nomor WhatsApp usaha"
  name="whatsapp"
  type="tel"
  inputmode="tel"
  autocomplete="tel"
  required
  value={values.whatsapp ?? ''}
  error={errors.whatsapp}
/>
<Isian label="Alamat" name="address" required value={values.address ?? ''} error={errors.address} />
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
<Isian
  label="Kecamatan"
  name="district"
  required
  value={values.district ?? ''}
  error={errors.district}
/>
