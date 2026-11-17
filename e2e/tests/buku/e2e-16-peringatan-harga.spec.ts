import { gotoReady } from '../../screens/hydration';
import { expect, test } from '../../fixtures/actors';
import { BookScreen } from '../../screens/buku';
import { ProposalScreen } from '../../screens/ajuan';

test(
  'E2E-16 harga setor di bawah HPP: peringatan hanya di konteks penitip, tidak di konteks toko',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'BR-AKT-47, BR-AKT-13, FR-AKT-16' },
  },
  async ({ asStore, asConsignor, factory }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    await factory.product(consignor.organization.id, { name: 'Roti Manis', sku: 'ROT-0001' });
    const page = consignor.page;
    const book = new BookScreen(page);
    await book.activate();
    await book.buyMaterial({ name: 'Adonan roti', unit: 'buah', content: '1', price: '51640' });
    await book.saveRecipe('Roti Manis', {
      yield: '40',
      conversion: '0',
      lines: [{ material: 'Adonan roti (buah)', qty: '1' }],
    });
    await expect(page.getByText('HPP standar Rp1.291,00 per unit')).toBeVisible();

    await gotoReady(page, `/app/ajuan/baru?toko=${store.organization.id}&nama=Warung%20Bu%20Sri`);
    const proposal = new ProposalScreen(page);
    await proposal.includeProduct('Roti Manis', { retail: '2000', deposit: '1200' });
    await expect(page.getByText('Rugi Rp91 per unit')).toBeVisible();
    await proposal.setDeposit('Roti Manis', '1750');
    await expect(page.getByText('Rugi Rp91 per unit')).toHaveCount(0);
    await proposal.setDeposit('Roti Manis', '1500');
    await expect(page.getByText('Margin 13,9%, di bawah target 25,0%')).toBeVisible();
    await proposal.signAndSend(consignor.user.password);
    await expect(page.getByRole('heading', { name: /Ajuan/ }).first()).toBeVisible();
    const proposalPath = new URL(page.url()).pathname;

    await gotoReady(store.page, proposalPath);
    await expect(store.page.getByText('Roti Manis').first()).toBeVisible();
    await expect(store.page.getByText(/Rugi Rp|di bawah target/)).toHaveCount(0);
    const storeCost = await store.page.request.get(`/api/ledger/products`);
    expect(storeCost.status()).not.toBe(200);
  },
);
