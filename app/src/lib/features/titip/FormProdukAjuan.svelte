<script lang="ts">
  import { moneyOf } from '#lib/domain/consignment.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import { MODEL_LABELS, optionsOf } from './labels';
  import type { ItemDraft } from './proposal.svelte';

  interface Props {
    items: ItemDraft[];
    isLocked?: boolean;
    errors: Record<string, string>;
  }

  let { items = $bindable(), isLocked = false, errors }: Props = $props();

  function perUnit(item: ItemDraft): string {
    const money = moneyOf(
      {
        model: item.model,
        retailPrice: item.retailPrice ?? 0,
        depositPrice: item.depositPrice ?? 0,
        commissionBps: Math.round((item.commissionPercent ?? 0) * 100),
      },
      1,
    );
    return `Hak penitip ${formatRupiah(money.consignor)}, untung toko ${formatRupiah(money.store)} per unit`;
  }

  function errorOf(index: number, field: string): string | undefined {
    return errors[`items.${index}.${field}`];
  }
</script>

<fieldset class="flex flex-col gap-4">
  <legend class="text-judul-kartu font-bold">Produk dan harga</legend>
  {#if errors.items}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{errors.items}</p>
  {/if}
  {#each items as item, index (item.productID)}
    <div class="flex flex-col gap-3 rounded-kontrol border-[1.5px] border-garis-tipis p-4">
      <label class="flex min-h-11 items-center gap-3 font-bold">
        <input
          type="checkbox"
          bind:checked={item.isIncluded}
          disabled={isLocked}
          class="size-5 accent-karbon"
        />
        {item.productName}
      </label>
      {#if item.isIncluded}
        <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-3">
          <Pilihan
            label="Model {item.productName}"
            name="model"
            options={optionsOf(MODEL_LABELS)}
            bind:value={item.model}
          />
          <IsianRupiah
            label="Harga jual {item.productName}"
            name="retail"
            bind:amount={item.retailPrice}
            error={errorOf(index, 'retail_price')}
          />
          {#if item.model === 'COMMISSION'}
            <Isian
              label="Komisi toko {item.productName} (%)"
              name="commission"
              type="number"
              min="0"
              max="50"
              step="0.25"
              bind:value={item.commissionPercent}
              error={errorOf(index, 'commission_bps')}
            />
          {:else}
            <IsianRupiah
              label="Harga setor {item.productName}"
              name="deposit"
              bind:amount={item.depositPrice}
              error={errorOf(index, 'deposit_price')}
            />
          {/if}
        </div>
        <p class="text-kecil text-tinta-redup">{perUnit(item)}</p>
      {/if}
    </div>
  {/each}
</fieldset>
