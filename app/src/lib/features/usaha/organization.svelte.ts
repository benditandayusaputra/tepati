import { invalidateAll } from '$app/navigation';
import { requestApi, type Result } from '#lib/features/akun/client.ts';

const LOCATION_TIMEOUT_MS = 15000;
const LOCATION_DENIED = 'Lokasi tidak bisa dibaca. Izinkan akses lokasi lalu coba lagi.';

export class OrganizationState {
  message = $state('');
  error = $state('');
  isBusy = $state(false);

  useCurrentLocation() {
    this.isBusy = true;
    navigator.geolocation.getCurrentPosition(
      (position) =>
        void this.run(
          () =>
            requestApi<null>('PUT', '/orgs/mine/location', {
              latitude: position.coords.latitude,
              longitude: position.coords.longitude,
            }),
          'Lokasi disimpan.',
        ),
      () => {
        this.isBusy = false;
        this.error = LOCATION_DENIED;
      },
      { enableHighAccuracy: true, timeout: LOCATION_TIMEOUT_MS },
    );
  }

  setLogo(fileID: string) {
    return this.run(
      () => requestApi<null>('PUT', '/orgs/mine/logo', { file_id: fileID }),
      'Logo diganti.',
    );
  }

  addPhoto(fileID: string) {
    return this.run(
      () => requestApi<null>('POST', '/orgs/mine/photos', { file_id: fileID }),
      'Foto ditambahkan.',
    );
  }

  private async run(action: () => Promise<Result<null>>, success: string) {
    this.isBusy = true;
    this.message = '';
    this.error = '';
    const result = await action();
    this.isBusy = false;
    if (!result.ok) {
      this.error = result.error.message;
      return;
    }
    this.message = success;
    await invalidateAll();
  }
}
