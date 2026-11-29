<script lang="ts">
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
</script>

<section
  aria-labelledby="usaha-anda"
  class="flex gap-3 rounded-kontrol bg-lembar p-4 shadow-lembar"
>
  <IkonTile name="toko" />
  <div class="min-w-0 flex-1">
    <h2 id="usaha-anda" class="text-[17px] leading-6 font-bold">Punya usaha?</h2>
    <p class="mt-1 text-kecil text-tinta-redup">
      Daftarkan toko, usaha titip jual, atau jasa titip Anda untuk mulai bermitra.
    </p>
    <div class="mt-3 flex flex-wrap gap-3">
      <Tombol href="/app/usaha/baru">Daftarkan usaha</Tombol>
      <Tombol variant="garis" href="/app/dokumen">Dokumen</Tombol>
    </div>
  </div>
</section>
