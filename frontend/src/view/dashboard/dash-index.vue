<script setup lang="ts">
import { ref, inject, computed, onMounted } from 'vue';
import { authService, rencanaService, TamuServices, pengantinService, RencanaItem, Pengantin, User } from '../../services/api';
import { tabunganService, type BudgetEvent, type SavingsSummary, type SavingsTransaction } from '../../services/tabunganService';

const user = ref<User>(authService.getUser() || { name: 'Pengantin', role: 'Calon Pengantin', username: 'user', id_user: '' });

// Read fresh cookie so account switches never use stale uid; keep raw trim for API requests.
const getActiveUid = (): string => {
  const fresh = authService.getUser();
  if (fresh) user.value = fresh;
  const raw = fresh?.id_user ?? fresh?.id ?? user.value?.id_user ?? '';
  return String(raw ?? '').trim();
};

const getUidCandidates = (): string[] => {
  const fresh = authService.getUser();
  const rawList = [fresh?.id_user, (fresh as User)?.id, fresh?.username];
  const out: string[] = [];
  for (const r of rawList) {
    const norm = String(r ?? '').trim().toLowerCase();
    if (norm && !out.includes(norm)) out.push(norm);
  }
  return out;
};

// Legacy Google Sheets exports may use variant column casings for id_user.
const pickItemUid = (item: Record<string, unknown>): string => {
  if (!item || typeof item !== 'object') return '';
  const keys = Object.keys(item);
  const direct = item['id_user'] ?? item['idUser'] ?? item['ID_USER'];
  if (direct !== undefined && direct !== null && String(direct).trim() !== '') {
    return String(direct).trim().toLowerCase();
  }
  const foundKey = keys.find((k) => {
    const c = k.toLowerCase().replace(/[\s_]+/g, '');
    return c === 'iduser' || c === 'userid' || c === 'user';
  });
  if (foundKey) return String(item[foundKey] ?? '').trim().toLowerCase();
  return '';
};

const isOwnedByUser = (itemIdUser: unknown, uid: string): boolean => {
  const candidates = getUidCandidates();
  const uidNorm = String(uid ?? '').trim().toLowerCase();
  if (uidNorm && !candidates.includes(uidNorm)) candidates.push(uidNorm);
  if (candidates.length === 0) return false;
  return candidates.includes(String(itemIdUser ?? '').trim().toLowerCase());
};

// Fall back to unowned legacy rows only when strict uid matching yields zero items.
const filterOwned = <T extends Record<string, unknown>>(data: T[]): T[] => {
  const strict = data.filter((item) => isOwnedByUser(pickItemUid(item), getActiveUid()));
  if (strict.length > 0) return strict;
  if (data.length > 0) {
    const legacy = data.filter((item) => !pickItemUid(item));
    if (legacy.length > 0) return legacy;
  }
  return strict;
};

const weddingProfileInjected = inject<ReturnType<typeof ref<Pengantin | null>>>('weddingProfile');
const sisaHariInjected = inject<ReturnType<typeof ref<number | null>>>('sisaHari');
const localWeddingProfile = ref<Pengantin | null>(null);

// Guard injected profile by id_user to prevent stale data flashing across account switches.
const weddingData = computed<Pengantin | null>(() => {
  if (localWeddingProfile.value) return localWeddingProfile.value;
  const injected = weddingProfileInjected?.value ?? null;
  if (!injected) return null;
  const uid = String(authService.getUser()?.id_user ?? authService.getUser()?.id ?? '').trim().toLowerCase();
  if (!uid) return null;
  return String(injected.id_user ?? '').trim().toLowerCase() === uid ? injected : null;
});

const calculateSisaHari = (tglStr?: string): number | null => {
  if (!tglStr) return null;
  const target = new Date(tglStr);
  if (isNaN(target.getTime())) return null;
  const now = new Date();
  const targetMid = new Date(target.getFullYear(), target.getMonth(), target.getDate());
  const nowMid = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  return Math.ceil((targetMid.getTime() - nowMid.getTime()) / (1000 * 60 * 60 * 24));
};

const fetchWeddingProfile = async () => {
  try {
    const uid = getActiveUid();
    const data = await pengantinService.getPengantin(uid);
    if (data && isOwnedByUser((data as Pengantin).id_user, uid)) {
      localWeddingProfile.value = data;
    } else {
      localWeddingProfile.value = null;
    }
  } catch (err) {
    console.warn('Gagal fetch wedding profile di dash-index:', err);
  }
};

const savingsSummary = ref<SavingsSummary | null>(null);
const savingsTargets = ref<BudgetEvent[]>([]);
const savingsTransactions = ref<SavingsTransaction[]>([]);
const selectedTarget = ref<string>('all');
const isLoadingTransaksi = ref(true);
const errorTransaksi = ref('');

const rencanaList = ref<RencanaItem[]>([]);
const jumlahRencana = ref(0);
const jumlahSelesai = ref(0);

const jumlahTamu = ref(0);
const jumlahTamuHadir = ref(0);

const isLoadingRencana = ref(true);
const isLoadingTamu = ref(true);

const errorRencana = ref('');

const scopedTransactions = computed(() => selectedTarget.value === 'all'
  ? savingsTransactions.value
  : savingsTransactions.value.filter((item) => String(item.target_id) === String(selectedTarget.value)));
const transaksiTerakhir = computed(() => scopedTransactions.value.slice(0, 4));
const jumlahTransaksi = computed(() => scopedTransactions.value.length);
const totalSaldo = computed(() => savingsSummary.value?.total_saldo_gabungan || 0);
const totalDebit = computed(() => savingsSummary.value?.total_masuk || 0);
const totalKredit = computed(() => savingsSummary.value?.total_keluar || 0);

const namaPassangan = computed(() => {
  const p = weddingData.value;
  if (!p) return 'Profil Pasangan Belum Diisi';
  const pria = p.calon_pengantin_pria?.trim() || '-';
  const wanita = p.calon_pengantin_wanita?.trim() || '-';
  return `${pria} & ${wanita}`;
});

const tanggalPernikahan = computed(() => {
  const tgl = weddingData.value?.tanggal_pernikahan;
  if (!tgl) return 'Belum diisi';
  const d = new Date(tgl);
  if (isNaN(d.getTime())) return tgl;
  return d.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
});

const lokasiPernikahan = computed(() => {
  return weddingData.value?.Lokasi?.trim() || 'Belum diisi';
});

const sisaHari = computed(() => {
  if (sisaHariInjected?.value !== null && sisaHariInjected?.value !== undefined) {
    return sisaHariInjected.value;
  }
  return calculateSisaHari(weddingData.value?.tanggal_pernikahan ?? undefined);
});

const sisaHariLabel = computed(() => {
  const n = sisaHari.value;
  if (n === null) return '-';
  if (n > 0) return `${n}`;
  if (n === 0) return 'Hari H';
  return `+${Math.abs(n)}`;
});

const sisaHariSubtext = computed(() => {
  const n = sisaHari.value;
  if (n === null) return 'Tanggal belum diisi';
  if (n > 0) return 'Hari Menuju Hari-H';
  if (n === 0) return 'Selamat! Hari-H Tiba!';
  return 'Hari sejak pernikahan';
});

const profilBelumLengkap = computed(() => {
  const p = weddingData.value;
  return !p?.calon_pengantin_pria && !p?.calon_pengantin_wanita;
});

const progresRencana = computed(() => {
  if (jumlahRencana.value === 0) return '0%';
  return `${Math.round((jumlahSelesai.value / jumlahRencana.value) * 100)}%`;
});

const progresSubtext = computed(() => {
  return `${jumlahSelesai.value} dari ${jumlahRencana.value} tugas selesai`;
});

const ringkasan = computed(() => [
  {
    label: 'Sisa Waktu',
    nilai: sisaHariLabel.value,
    subtext: sisaHariSubtext.value,
    icon: 'bi bi-calendar2-heart-fill',
    badgeClass: 'shadcn-badge-primary',
    bg: 'card-bg-primary'
  },
  {
    label: 'Progress',
    nilai: progresRencana.value,
    subtext: progresSubtext.value,
    icon: 'bi bi-check2-circle',
    badgeClass: 'shadcn-badge-success',
    bg: 'card-bg-success'
  },
  {
    label: 'Tabungan',
    nilai: isLoadingTransaksi.value ? 'Memuat...' : formatRupiah(totalSaldo.value),
    subtext: isLoadingTransaksi.value ? 'Mengambil ringkasan' : `Vian ${formatRupiah(savingsSummary.value?.vian.saldo || 0)} | Vio ${formatRupiah(savingsSummary.value?.vio.saldo || 0)}`,
    icon: 'bi bi-wallet2',
    badgeClass: 'shadcn-badge-warning',
    bg: 'card-bg-warning'
  },
  {
    label: 'Tamu',
    nilai: isLoadingTamu.value ? 'Memuat...' : `${jumlahTamu.value} Orang`,
    subtext: isLoadingTamu.value ? 'Mengambil data RSVP' : `${jumlahTamuHadir.value} sudah konfirmasi hadir`,
    icon: 'bi bi-people-fill',
    badgeClass: 'shadcn-badge-info',
    bg: 'card-bg-info'
  }
]);

const checklistPreview = computed(() => rencanaList.value.slice(0, 5));

const formatRupiah = (value: number | string) => {
  const n = Number(value);
  if (Number.isNaN(n)) return String(value || '-');
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0
  }).format(n);
};

const normKonfirmasi = (v: unknown): string => String(v ?? '').trim().toLowerCase();
const normStatus = (v: unknown): string => String(v ?? '').trim().toLowerCase();

const targetStorageKey = () => `wedding-planner-dashboard-target:${getActiveUid() || 'shared'}`;
let summaryRequestId = 0;

const fetchSavingsSummary = async (showLoading = true) => {
  const requestId = ++summaryRequestId;
  if (showLoading) isLoadingTransaksi.value = true;
  errorTransaksi.value = '';
  try {
    const scope = selectedTarget.value === 'all' ? null : selectedTarget.value;
    const data = await tabunganService.getSummary(scope);
    if (requestId === summaryRequestId) savingsSummary.value = data;
  } catch (error) {
    console.error('Gagal memuat ringkasan tabungan:', error);
    if (requestId === summaryRequestId) errorTransaksi.value = 'Gagal memuat ringkasan tabungan.';
  } finally {
    if (requestId === summaryRequestId) isLoadingTransaksi.value = false;
  }
};

const fetchTabungan = async () => {
  isLoadingTransaksi.value = true;
  errorTransaksi.value = '';
  try {
    const [events, transactions] = await Promise.all([
      tabunganService.getBudgetEvents(),
      tabunganService.getTransactions(),
    ]);
    savingsTargets.value = events;
    savingsTransactions.value = transactions;
    let saved = 'all';
    try { saved = localStorage.getItem(targetStorageKey()) || 'all'; } catch { /* abaikan storage penuh/private */ }
    if (saved !== 'all' && events.some((event) => String(event.id) === saved)) {
      selectedTarget.value = saved;
    } else if (selectedTarget.value !== 'all' && !events.some((event) => String(event.id) === selectedTarget.value)) {
      selectedTarget.value = 'all';
    }
    await fetchSavingsSummary(false);
  } catch (error) {
    console.error('Gagal memuat tabungan:', error);
    errorTransaksi.value = 'Gagal memuat ringkasan tabungan.';
    isLoadingTransaksi.value = false;
  }
};

const selectTarget = async (value: string) => {
  if (selectedTarget.value === value) return;
  selectedTarget.value = value;
  try { localStorage.setItem(targetStorageKey(), value); } catch { /* abaikan storage penuh/private */ }
  await fetchSavingsSummary();
};

const fetchRencana = async () => {
  isLoadingRencana.value = true;
  errorRencana.value = '';
  try {
    const uid = getActiveUid();
    const data = await rencanaService.getRencana(uid);
    const mine = filterOwned((Array.isArray(data) ? data : []) as unknown as Record<string, unknown>[]) as unknown as RencanaItem[];
    rencanaList.value = mine;
    jumlahRencana.value = mine.length;
    jumlahSelesai.value = mine.filter(r => normStatus(r.status) === 'selesai').length;
  } catch (error) {
    console.error('Gagal memuat rencana:', error);
    errorRencana.value = 'Gagal memuat daftar rencana.';
  } finally {
    isLoadingRencana.value = false;
  }
};

const fetchTamu = async () => {
  isLoadingTamu.value = true;
  try {
    const uid = getActiveUid();
    const data = await TamuServices.getTamu(uid);
    const raw = Array.isArray(data) ? data : [];
    const mine = filterOwned(raw as unknown as Record<string, unknown>[]) as unknown as typeof raw;
    jumlahTamu.value = mine.length;
    jumlahTamuHadir.value = mine.filter(t => normKonfirmasi((t as unknown as Record<string, unknown>)['konfirmasi']) === 'hadir').length;
  } catch (error) {
    console.error('Gagal memuat tamu:', error);
  } finally {
    isLoadingTamu.value = false;
  }
};

onMounted(async () => {
  getActiveUid();
  await Promise.all([fetchWeddingProfile(), fetchTabungan(), fetchRencana(), fetchTamu()]);
});
</script>

<template>
  <div class="dash-content d-flex flex-column gap-3 gap-md-4">
    <section class="shadcn-card p-3 p-sm-4">
      <div class="d-flex flex-column flex-md-row justify-content-between align-items-start align-items-md-center gap-3">
        <div class="flex-grow-1">
          <span class="shadcn-badge shadcn-badge-primary mb-2">
            <i class="bi bi-heart-fill" aria-hidden="true"></i> Rencana Pernikahan Mandiri
          </span>
          <h2 class="h4 fw-bold text-dark mb-1 text-break">{{ namaPassangan }}</h2>
          <p class="text-secondary mb-0 d-flex flex-wrap gap-2 gap-sm-3 small mt-2">
            <span><i class="bi bi-calendar-event me-1 text-primary" aria-hidden="true"></i>{{ tanggalPernikahan }}</span>
            <span><i class="bi bi-geo-alt me-1 text-primary" aria-hidden="true"></i>{{ lokasiPernikahan }}</span>
            <span>
              <i class="bi bi-person me-1 text-primary" aria-hidden="true"></i>Akun: {{ user.name }}
              <span v-if="user.id_user" class="shadcn-badge shadcn-badge-neutral ms-1">ID: {{ user.id_user }}</span>
            </span>
          </p>
        </div>

        <div class="countdown-box shadcn-surface-muted text-center p-3 flex-shrink-0" style="min-width: 150px;">
          <span v-if="sisaHari === null" class="text-secondary small d-block text-center">Tanggal<br class="d-none d-md-block"> belum diisi</span>
          <template v-else>
            <span
              class="display-6 fw-bold lh-1 d-block"
              :class="sisaHari > 0 ? 'text-primary' : sisaHari === 0 ? 'text-success' : 'text-secondary'"
            >
              {{ sisaHariLabel }}
            </span>
            <span class="d-block text-secondary small fw-semibold mt-1">{{ sisaHariSubtext }}</span>
          </template>
        </div>
      </div>
    </section>

    <section class="shadcn-card p-3 p-sm-4 dash-savings-section" aria-labelledby="dash-savings-heading">
      <div class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-2 mb-3">
        <div>
          <h2 id="dash-savings-heading" class="h5 fw-bold mb-1 text-dark">
            <i class="bi bi-wallet2 text-primary me-2" aria-hidden="true"></i>Ringkasan Tabungan
          </h2>
          <small class="text-secondary">Pilih target untuk melihat saldo dan progres tiap kantong tabungan.</small>
        </div>
        <router-link to="/dashboard/transaksi" class="btn btn-sm btn-outline-primary px-3 align-self-start align-self-sm-center">
          Kelola Tabungan
        </router-link>
      </div>

      <div class="dash-target-pills mb-3" role="group" aria-label="Pilih Target Tabungan">
        <button
          type="button"
          class="dash-target-pill"
          :class="{ active: selectedTarget === 'all' }"
          :aria-pressed="selectedTarget === 'all'"
          @click="selectTarget('all')"
        >Semua Target</button>
        <button
          v-for="event in savingsTargets"
          :key="event.id"
          type="button"
          class="dash-target-pill"
          :class="{ active: selectedTarget === String(event.id) }"
          :aria-pressed="selectedTarget === String(event.id)"
          @click="selectTarget(String(event.id))"
        >{{ event.name }}</button>
      </div>

      <div v-if="errorTransaksi" class="alert alert-danger py-2 px-3 small d-flex justify-content-between align-items-center gap-2" role="alert">
        <span>{{ errorTransaksi }}</span>
        <button type="button" class="btn btn-sm btn-shadcn-outline" @click="fetchTabungan">Coba Lagi</button>
      </div>

      <div v-else-if="isLoadingTransaksi && !savingsSummary" class="text-center py-4 text-secondary">
        <div class="spinner-border spinner-border-sm text-primary mb-2" role="status"></div>
        <p class="small mb-0">Memuat ringkasan tabungan...</p>
      </div>

      <div v-else-if="savingsSummary" class="row g-2 g-sm-3" :class="{ 'dash-summary-loading': isLoadingTransaksi }">
        <div class="col-12 col-md-4">
          <div class="dash-saving-box dash-saving-highlight h-100">
            <span class="dash-saving-label">Total Saldo Gabungan</span>
            <strong class="dash-saving-value">{{ formatRupiah(savingsSummary.total_saldo_gabungan) }}</strong>
            <small class="dash-saving-meta">Sudah Terbayar di Budget: <b class="text-success">{{ formatRupiah(savingsSummary.total_actual_budget || 0) }}</b></small>
          </div>
        </div>
        <div class="col-6 col-md-4">
          <div class="dash-saving-box h-100">
            <span class="dash-saving-label">Saldo Vian</span>
            <strong class="dash-saving-value">{{ formatRupiah(savingsSummary.vian.saldo) }}</strong>
            <small class="dash-saving-meta">Masuk <b class="text-success">{{ formatRupiah(savingsSummary.vian.masuk) }}</b><br>Keluar <b class="text-danger">{{ formatRupiah(savingsSummary.vian.keluar) }}</b></small>
          </div>
        </div>
        <div class="col-6 col-md-4">
          <div class="dash-saving-box h-100">
            <span class="dash-saving-label">Saldo Vio</span>
            <strong class="dash-saving-value">{{ formatRupiah(savingsSummary.vio.saldo) }}</strong>
            <small class="dash-saving-meta">Masuk <b class="text-success">{{ formatRupiah(savingsSummary.vio.masuk) }}</b><br>Keluar <b class="text-danger">{{ formatRupiah(savingsSummary.vio.keluar) }}</b></small>
          </div>
        </div>
        <div class="col-12">
          <div class="dash-saving-box">
            <div class="d-flex align-items-center justify-content-between gap-2 flex-wrap">
              <span class="dash-saving-label">Total Terkumpul</span>
              <span class="shadcn-badge shadcn-badge-primary">{{ savingsSummary.persentase_tercapai || 0 }}% tercapai</span>
            </div>
            <strong class="dash-saving-value mt-2">
              {{ formatRupiah(savingsSummary.total_terkumpul) }}
              <span class="dash-saving-target">/ {{ formatRupiah(savingsSummary.total_target) }}</span>
            </strong>
            <div class="progress my-2" style="height: 8px; border-radius: 4px; background-color: #ede5fd;">
              <div
                class="progress-bar bg-primary"
                role="progressbar"
                :style="{ width: `${savingsSummary.persentase_tercapai || 0}%` }"
                :aria-valuenow="savingsSummary.persentase_tercapai || 0"
                aria-valuemin="0"
                aria-valuemax="100"
                aria-label="Progres Total Terkumpul"
              ></div>
            </div>
            <small class="dash-saving-meta">{{ savingsSummary.persentase_tercapai || 0 }}% tercapai · butuh {{ formatRupiah(savingsSummary.sisa_kebutuhan) }} lagi.</small>
          </div>
        </div>
      </div>
    </section>

    <section class="row g-2 g-sm-3 stat-grid" aria-label="Ringkasan Statistik">
      <div v-for="(item, idx) in ringkasan" :key="idx" class="col-6 col-xl-3">
        <div :class="item.bg" class="shadcn-card p-3 p-sm-4 h-100 stat-card ">
          <div class="d-flex align-items-start justify-content-between mb-2 gap-2">
            <div class="overflow-hidden flex-grow-1" style="min-width: 0;">
              <small class="text-secondary d-block fw-semibold text-truncate stat-label">{{ item.label }}</small>
              <div class="fw-bold mb-0 mt-1 text-dark stat-value">{{ item.nilai }}</div>
            </div>
            <div :class="item.badgeClass" class="shadcn-badge flex-shrink-0 stat-icon justify-content-center" style="width: 40px; height: 40px; padding: 0;">
              <i :class="item.icon" class="fs-5" aria-hidden="true"></i>
            </div>
          </div>
          <small class="text-secondary d-block stat-subtext">{{ item.subtext }}</small>
        </div>
      </div>
    </section>

    <section class="row g-3 g-md-4">
      <div class="col-12 col-lg-7">
        <div class="shadcn-card p-3 p-sm-4 h-100 d-flex flex-column">
          <div class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-2 mb-3 pb-2 border-bottom">
            <div>
              <h2 class="h5 fw-bold mb-0 text-dark">
                <i class="bi bi-check2-square text-primary me-2" aria-hidden="true"></i>Checklist Persiapan
              </h2>
              <small class="text-secondary">{{ progresSubtext }}</small>
            </div>
            <router-link to="/dashboard/rencana" class="btn btn-sm btn-outline-primary px-3 align-self-start align-self-sm-center">
              Lihat Semua
            </router-link>
          </div>

          <div v-if="isLoadingRencana" class="text-center py-4 text-secondary">
            <div class="spinner-border spinner-border-sm text-primary mb-2" role="status"></div>
            <p class="small mb-0">Memuat rencana...</p>
          </div>

          <div v-else-if="errorRencana" class="alert alert-danger py-2 px-3 small d-flex justify-content-between align-items-center gap-2" role="alert">
            <span>{{ errorRencana }}</span>
            <button type="button" class="btn btn-sm btn-shadcn-outline" @click="fetchRencana">Coba Lagi</button>
          </div>

          <div v-else-if="checklistPreview.length === 0" class="text-center py-4 text-secondary">
            <i class="bi bi-clipboard-x fs-2 d-block mb-2 text-secondary" aria-hidden="true"></i>
            <p class="small mb-0">Belum ada rencana. <router-link to="/dashboard/rencana">Tambah sekarang</router-link></p>
          </div>

          <div v-else class="list-group list-group-flush">
            <div
              v-for="item in checklistPreview"
              :key="item.id"
              class="list-group-item d-flex justify-content-between align-items-center px-0 py-3 gap-2"
            >
              <div class="d-flex align-items-center gap-2 flex-grow-1 overflow-hidden">
                <i
                  class="bi flex-shrink-0 fs-5"
                  :class="item.status === 'selesai' ? 'bi-check-circle-fill text-success' : 'bi-circle text-secondary'"
                  aria-hidden="true"
                ></i>
                <span
                  class="text-break"
                  :class="item.status === 'selesai' ? 'text-decoration-line-through text-secondary small' : 'fw-medium text-dark small'"
                >
                  {{ item.TugasRencana }}
                </span>
              </div>
              <span
                class="shadcn-badge flex-shrink-0"
                :class="item.status === 'selesai' ? 'shadcn-badge-success' : 'shadcn-badge-warning'"
              >
                {{ item.status === 'selesai' ? 'Selesai' : 'Pending' }}
              </span>
            </div>
          </div>

          <div v-if="!isLoadingRencana && jumlahRencana > 0" class="mt-auto pt-3 border-top">
            <div class="d-flex justify-content-between small text-secondary mb-1">
              <span>Progress</span>
              <span class="fw-semibold text-primary">{{ progresRencana }}</span>
            </div>
            <div class="progress" style="height: 8px; border-radius: 4px; background-color: #ede5fd;">
              <div
                class="progress-bar bg-primary"
                role="progressbar"
                :style="{ width: progresRencana }"
                :aria-valuenow="jumlahSelesai"
                :aria-valuemax="jumlahRencana"
                aria-label="Persentase selesai checklist"
              ></div>
            </div>
          </div>
        </div>
      </div>

      <div class="col-12 col-lg-5">
        <div class="shadcn-card p-3 p-sm-4 h-100 d-flex flex-column">
          <div class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-2 mb-3 pb-2 border-bottom">
            <div>
              <h2 class="h5 fw-bold mb-0 text-dark">
                <i class="bi bi-receipt text-primary me-2" aria-hidden="true"></i>Transaksi Terakhir
              </h2>
              <small class="text-secondary">{{ isLoadingTransaksi ? 'Memuat...' : `${jumlahTransaksi} transaksi total` }}</small>
            </div>
            <router-link to="/dashboard/transaksi" class="btn btn-sm btn-outline-primary px-3 align-self-start align-self-sm-center">
              Lihat Semua
            </router-link>
          </div>

          <div v-if="isLoadingTransaksi" class="text-center py-4 text-secondary">
            <div class="spinner-border spinner-border-sm text-primary mb-2" role="status"></div>
            <p class="small mb-0">Memuat transaksi...</p>
          </div>

          <div v-else-if="errorTransaksi" class="alert alert-danger py-2 px-3 small d-flex justify-content-between align-items-center gap-2" role="alert">
            <span>{{ errorTransaksi }}</span>
            <button type="button" class="btn btn-sm btn-shadcn-outline" @click="fetchTabungan">Coba Lagi</button>
          </div>

          <div v-else-if="transaksiTerakhir.length === 0" class="text-center py-4 text-secondary">
            <i class="bi bi-wallet2 fs-2 d-block mb-2 text-secondary" aria-hidden="true"></i>
            <p class="small mb-0">Belum ada transaksi. <router-link to="/dashboard/transaksi">Tambah sekarang</router-link></p>
          </div>

          <div v-else class="dash-trx-list">
            <div
              v-for="trx in transaksiTerakhir"
              :key="trx.id_transaksi"
              class="dash-trx-row"
            >
              <div
                class="dash-trx-icon flex-shrink-0"
                :class="Number(trx.Kredit_Debit) < 0 ? 'shadcn-badge-danger' : 'shadcn-badge-success'"
              >
                <i
                  class="bi"
                  :class="Number(trx.Kredit_Debit) < 0 ? 'bi-arrow-up-right' : 'bi-arrow-down-left'"
                  aria-hidden="true"
                ></i>
              </div>

              <div class="dash-trx-main">
                <div class="dash-trx-title" :title="trx.Keterangan || '-'">{{ trx.Keterangan || '-' }}</div>
                <div class="dash-trx-meta">
                  <span>{{ trx.tanggal || '-' }}</span>
                  <span class="dash-trx-dot">•</span>
                  <span>{{ trx.Kategori || '-' }}</span>
                </div>
              </div>

              <div class="dash-trx-side flex-shrink-0">
                <div
                  class="dash-trx-amount"
                  :class="Number(trx.Kredit_Debit) < 0 ? 'text-danger' : 'text-success'"
                >{{ (Number(trx.Kredit_Debit) < 0 ? '-' : '+') + formatRupiah(Math.abs(Number(trx.Kredit_Debit))) }}</div>
                <span
                  class="shadcn-badge dash-trx-badge"
                  :class="Number(trx.Kredit_Debit) >= 0 ? 'shadcn-badge-success' : 'shadcn-badge-danger'"
                >{{ Number(trx.Kredit_Debit) >= 0 ? 'Debit' : 'Kredit' }}</span>
              </div>
            </div>
          </div>

          <div v-if="!isLoadingTransaksi && jumlahTransaksi > 0" class="mt-auto pt-3 border-top">
            <div class="d-flex justify-content-between align-items-center mb-1">
              <small class="text-secondary">Total Debit</small>
              <span class="fw-semibold text-success small">{{ formatRupiah(totalDebit) }}</span>
            </div>
            <div class="d-flex justify-content-between align-items-center mb-1">
              <small class="text-secondary">Total Kredit</small>
              <span class="fw-semibold text-danger small">{{ formatRupiah(totalKredit) }}</span>
            </div>
            <div class="d-flex justify-content-between align-items-center pt-2 border-top mt-1">
              <small class="fw-bold text-dark">Saldo</small>
              <span class="fw-bold" :class="totalSaldo >= 0 ? 'text-success' : 'text-danger'">{{ formatRupiah(totalSaldo) }}</span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <section v-if="profilBelumLengkap" class="shadcn-card p-3 p-sm-4">
      <div class="d-flex flex-column flex-sm-row align-items-start align-items-sm-center justify-content-between gap-3">
        <div class="d-flex align-items-center gap-3 flex-grow-1">
          <div class="shadcn-badge shadcn-badge-primary justify-content-center flex-shrink-0" style="width: 48px; height: 48px; padding: 0;">
            <i class="bi bi-person-heart fs-4" aria-hidden="true"></i>
          </div>
          <div>
            <h3 class="h6 fw-bold text-dark mb-1">Lengkapi Data Pernikahan Anda</h3>
            <small class="text-secondary">Isi nama pengantin, tanggal, dan lokasi agar dashboard tampil lebih personal.</small>
          </div>
        </div>
        <router-link to="/dashboard/akun" class="btn btn-primary btn-sm px-4 flex-shrink-0 align-self-stretch align-self-sm-center text-center d-inline-flex align-items-center justify-content-center" style="min-height: 44px;">
          <i class="bi bi-pencil me-1" aria-hidden="true"></i> Lengkapi
        </router-link>
      </div>
    </section>
  </div>
</template>

<style scoped>
.stat-value {
  font-size: 1.15rem;
  word-break: break-word;
  line-height: 1.25;
}

.stat-subtext {
  font-size: 0.75rem;
  white-space: normal;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
  min-height: 2.1em;
}

.dash-trx-list {
  display: flex;
  flex-direction: column;
  background: #ffffff;
  border: 1px solid var(--shadcn-border);
  border-radius: 0.5rem;
  overflow: hidden;
}

.dash-trx-row {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.7rem 0.8rem;
  background: #ffffff;
}

.dash-trx-row + .dash-trx-row {
  border-top: 1px solid #f4f4f5;
}

.dash-trx-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  padding: 0;
  border-radius: 50%;
  border: 1px solid transparent;
  font-size: 1rem;
}

.dash-trx-main {
  flex: 1 1 auto;
  min-width: 0;
}

.dash-trx-title {
  font-weight: 700;
  color: #18181b;
  font-size: 0.85rem;
  line-height: 1.3;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.dash-trx-meta {
  font-size: 0.72rem;
  color: #52525b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 1px;
}

.dash-trx-dot {
  margin: 0 0.3rem;
}

.dash-trx-side {
  text-align: right;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.2rem;
}

.dash-trx-amount {
  font-weight: 700;
  font-size: 0.82rem;
  white-space: nowrap;
}

.dash-trx-badge {
  font-size: 0.65rem;
  padding: 0.15rem 0.45rem;
}

.dash-savings-section {
  border-color: #e4dcfb;
}

.dash-target-pills {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  overflow-x: auto;
  padding: 2px 1px 4px;
  scrollbar-width: none;
}

.dash-target-pills::-webkit-scrollbar {
  display: none;
}

.dash-target-pill {
  flex: none;
  border: 1px solid #e4e4e7;
  background: #ffffff;
  color: #52525b;
  border-radius: 999px;
  padding: 0.45rem 0.85rem;
  font-size: 0.78rem;
  font-weight: 600;
  line-height: 1.2;
  transition: background 0.15s, border-color 0.15s, color 0.15s;
}

.dash-target-pill.active {
  background: #7c3aed;
  border-color: #7c3aed;
  color: #ffffff;
}

.dash-target-pill:focus-visible {
  outline: 2px solid #7c3aed;
  outline-offset: 2px;
}

.dash-saving-box {
  border: 1px solid #ece7fb;
  border-radius: 0.85rem;
  background: #fbfaff;
  padding: 0.85rem 0.95rem;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}

.dash-saving-highlight {
  background: linear-gradient(145deg, #f1ebff, #ffffff 78%);
  border-color: #d8ccfb;
}

.dash-saving-label {
  color: #52525b;
  font-size: 0.72rem;
  font-weight: 600;
}

.dash-saving-value {
  color: #18181b;
  font-size: clamp(1rem, 2.3vw, 1.3rem);
  font-weight: 700;
  line-height: 1.25;
  overflow-wrap: anywhere;
  font-variant-numeric: tabular-nums;
}

.dash-saving-target {
  color: #71717a;
  font-size: 0.82rem;
  font-weight: 500;
}

.dash-saving-meta {
  color: #52525b;
  font-size: 0.72rem;
  line-height: 1.5;
  font-variant-numeric: tabular-nums;
}

.dash-summary-loading {
  opacity: 0.65;
  transition: opacity 0.15s;
}

@media (max-width: 575.98px) {
  .dash-content {
    gap: 0.75rem;
  }

  .countdown-box {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    padding: 0.75rem;
  }

  .countdown-box .display-6 {
    font-size: 2rem;
  }

  .stat-grid {
    margin-left: -0.25rem;
    margin-right: -0.25rem;
  }

  .stat-grid > div {
    padding-left: 0.25rem;
    padding-right: 0.25rem;
  }

  .stat-value {
    font-size: 0.92rem;
  }

  .stat-label {
    font-size: 0.7rem;
  }

  .stat-subtext {
    font-size: 0.68rem;
  }

  .stat-icon {
    width: 36px !important;
    height: 36px !important;
  }

  .stat-icon i {
    font-size: 1rem !important;
  }
}
</style>
