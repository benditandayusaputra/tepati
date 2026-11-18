<script lang="ts">
  import PilihKota from '#lib/features/wilayah/PilihKota.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import type { Region } from './types';

  interface Props {
    provinces: Region[];
    values: Record<string, string>;
    errors: Record<string, string>;
  }

  let { provinces, values, errors }: Props = $props();
  const initialValue = (field: string) => values[field] ?? '';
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
<PilihKota
  {provinces}
  provinceCode={initialValue('province_code')}
  cityCode={initialValue('city_code')}
  {errors}
/>
<Isian
  label="Kecamatan"
  name="district"
  required
  value={values.district ?? ''}
  error={errors.district}
/>
