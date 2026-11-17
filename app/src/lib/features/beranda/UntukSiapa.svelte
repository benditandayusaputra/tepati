<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import { ROLES, type RoleCard } from './points';

  const HEADS: Record<RoleCard['tone'], { head: string; tile: string }> = {
    jual: { head: 'bg-salinan-jual', tile: 'text-cap-magenta border-cap-magenta' },
    toko: { head: 'bg-karbon-lembut', tile: 'text-karbon border-karbon' },
    jastip: { head: 'bg-salinan-jastip', tile: 'text-cap-kuning border-cap-kuning' },
  };
</script>

<section id="siapa" aria-labelledby="judul-siapa" class="wadah jarak-bagian">
  <h2 id="judul-siapa" class="text-judul-bagian font-extrabold">Untuk siapa</h2>
  <p class="mt-2 text-[17px] leading-[26px] text-tinta-redup">
    Tiga peran, satu catatan yang sama. Satu akun bisa memegang lebih dari satu peran.
  </p>
  <div class="mt-7 grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-3">
    {#each ROLES as role (role.title)}
      <article
        class="flex flex-col gap-[18px] rounded-kartu bg-lembar px-3.5 pt-3.5 pb-5 hp:grid hp:grid-cols-2 hp:items-start hp:gap-x-6 hp:gap-y-3.5 laptop:flex"
      >
        <div class="rounded-ikon p-[18px] hp:col-start-1 hp:row-start-1 {HEADS[role.tone].head}">
          <span
            class="flex size-13 items-center justify-center rounded-[14px] border-2 bg-lembar {HEADS[
              role.tone
            ].tile}"
          >
            <Ikon name={role.icon} size={26} />
          </span>
          <h3 class="mt-3.5 text-judul-kartu font-extrabold">{role.title}</h3>
          <p class="mt-1.5 text-[15px] leading-[23px] text-tinta-redup">{role.who}</p>
        </div>
        <ul class="grid gap-3 px-1.5 hp:col-start-2 hp:row-span-2 hp:row-start-1 hp:self-center">
          {#each role.benefits as benefit (benefit)}
            <li class="flex items-start gap-2.5">
              <span
                class="flex size-6 flex-none items-center justify-center rounded-full bg-hijau-lembut text-cap-hijau"
              >
                <svg width="14" height="14" viewBox="0 0 24 24" aria-hidden="true">
                  <path
                    d="M5 12.5l4.5 4.5L19 7.5"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="3"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  />
                </svg>
              </span>
              <span>{benefit}</span>
            </li>
          {/each}
        </ul>
        <a
          href="/daftar"
          class="mx-1.5 mt-auto flex min-h-12 items-center justify-center rounded-kontrol border-[1.5px] border-garis-isian px-5 py-3 text-center text-[15px] leading-5 font-bold text-tinta no-underline hp:col-start-1 hp:row-start-2 hp:m-0 laptop:mx-1.5 laptop:mt-auto"
        >
          {role.action}
        </a>
      </article>
    {/each}
  </div>
</section>
