<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useDialogA11y } from '../../composables/useDialogA11y';
import {
  tabunganService, isSavingsLocal,
  type BudgetEvent, type BudgetGroup, type BudgetPayment, type BudgetStatus, type BudgetSubEvent,
  type SavingsOwner, type SavingsSummary, type SavingsTransaction, type SavingsType,
} from '../../services/tabunganService';

type Tab = 'summary' | 'budget' | 'history';
type ModalKind = 'transaction' | 'event' | 'subevent' | 'group' | 'item' | 'payment' | null;

const tab = ref<Tab>('summary');
const summary = ref<SavingsSummary | null>(null);
const events = ref<BudgetEvent[]>([]);
const transactions = ref<SavingsTransaction[]>([]);
const loading = ref(true);
const localMode = ref(isSavingsLocal());
const pageError = ref('');
const busy = ref(false);
const modalKind = ref<ModalKind>(null);
const modalRef = ref<HTMLElement | null>(null);
const detailRef = ref<HTMLElement | null>(null);
const confirmRef = ref<HTMLElement | null>(null);
const confirmOpen = ref(false);
const confirmTitle = ref('');
const confirmMessage = ref('');
const actionError = ref('');
const confirmBusy = ref(false);
let confirmAction: (() => Promise<void>) | null = null;
const editingId = ref<number | string | null>(null);
const editingTransaction = ref<SavingsTransaction | null>(null);

const selectedEventId = ref<number | null>(null);
const selectedSubId = ref<number | null>(null);
const expandedGroupIds = ref<number[]>([]);
const detailItemId = ref<number | null>(null);

const transactionForm = ref({ type: 'masuk' as SavingsType, owner: 'vian' as SavingsOwner, amount: '', date: today(), target_id: 0, description: '' });
const eventForm = ref({ name: '', description: '' });
const subEventForm = ref({ name: '' });
const groupForm = ref({ name: '' });
const itemForm = ref({ group_id: 0, name: '', total_price: '', notes: '' });
const detailForm = ref({ name: '', total_price: '', notes: '' });
const paymentForm = ref({ item_id: 0, owner: 'vian' as 'vian' | 'vio', amount: '', payment_date: today(), note: '' });

const search = ref('');
const range = ref('all');
const fromDate = ref('');
const toDate = ref('');
const ownerFilter = ref('all');
const typeFilter = ref('all');
const targetFilter = ref('all');

function dateOnly(date: Date) { return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`; }
function today() { return dateOnly(new Date()); }
function number(value: string | number) { return Number(value); }
function rupiah(value: number | string) {
  const amount = Math.round(Number(value) || 0);
  return `${amount < 0 ? '-' : ''}Rp${new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(Math.abs(amount))}`;
}
function shortRupiah(value: number | string) {
  const amount = Math.round(Number(value) || 0);
  if (amount >= 1_000_000_000) return `Rp${(amount / 1_000_000_000).toLocaleString('id-ID', { maximumFractionDigits: 1 })}M`;
  if (amount >= 1_000_000) return `Rp${(amount / 1_000_000).toLocaleString('id-ID', { maximumFractionDigits: 1 })}jt`;
  if (amount >= 1_000) return `Rp${(amount / 1_000).toLocaleString('id-ID', { maximumFractionDigits: 1 })}rb`;
  return rupiah(amount);
}
function signedRupiah(value: number) { return `${value < 0 ? '-' : '+'}${rupiah(Math.abs(value))}`; }
function percent(current: number, target: number) { return target > 0 ? Math.min(100, Math.max(0, Math.round(current / target * 100))) : 0; }
function statusLabel(status: BudgetStatus) {
  return status === 'paid' ? 'Lunas' : status === 'dp' ? 'DP' : status === 'self_free' ? 'Sendiri / Gratis' : 'Belum';
}
function statusIcon(status: BudgetStatus) {
  return status === 'paid' ? 'bi-check-circle-fill' : status === 'dp' ? 'bi-clock-history' : status === 'self_free' ? 'bi-house-heart-fill' : 'bi-circle';
}

const modalOpen = computed(() => modalKind.value !== null);
const detailOpen = computed(() => detailItemId.value !== null && modalKind.value === null && !confirmOpen.value);
useDialogA11y(modalOpen, () => { if (!busy.value) modalKind.value = null; }, modalRef);
useDialogA11y(detailOpen, () => { if (!busy.value) closeDetail(); }, detailRef);
useDialogA11y(confirmOpen, () => { if (!confirmBusy.value) confirmOpen.value = false; }, confirmRef);

const activeEvent = computed(() => events.value.find((event) => event.id === selectedEventId.value) || events.value[0] || null);
const activeSub = computed(() => {
  const event = activeEvent.value;
  if (!event) return null;
  return event.sub_events.find((sub) => sub.id === selectedSubId.value) || event.sub_events[0] || null;
});
const detailInfo = computed(() => {
  if (detailItemId.value === null) return null;
  for (const event of events.value) {
    for (const sub of event.sub_events) {
      for (const group of sub.groups) {
        const item = group.items.find((row) => row.id === detailItemId.value);
        if (item) return { event, sub, group, item };
      }
    }
  }
  return null;
});
const detailItem = computed(() => detailInfo.value?.item || null);
const modalTitle = computed(() => {
  switch (modalKind.value) {
    case 'transaction': return editingId.value ? 'Ubah Transaksi' : 'Catat Transaksi';
    case 'event': return editingId.value ? 'Ubah Event' : 'Tambah Event';
    case 'subevent': return editingId.value ? 'Ubah Sub-Acara' : 'Tambah Sub-Acara';
    case 'group': return editingId.value ? 'Ubah Grup' : 'Tambah Grup';
    case 'item': return editingId.value ? 'Ubah Item Anggaran' : 'Tambah Item Anggaran';
    case 'payment': return editingId.value ? 'Ubah Pembayaran' : 'Catat Pembayaran';
    default: return '';
  }
});

const targetTotal = computed(() => events.value.reduce((sum, event) => sum + event.total_price, 0));
const recent = computed(() => transactions.value.slice(0, 3));
const targetSummaries = computed(() => summary.value?.by_target || []);
function isBudgetTransaction(item: SavingsTransaction) { return item.category_scope === 'budget_payment'; }
function targetName(targetId?: number | string | null) {
  return events.value.find((event) => event.id === Number(targetId))?.name || 'Tanpa Target';
}
const filtered = computed(() => transactions.value.filter((item) => {
  const normalized = search.value.trim().toLowerCase();
  const targetMatch = targetFilter.value === 'all' || String(item.target_id) === String(targetFilter.value);
  return (!normalized || item.Keterangan.toLowerCase().includes(normalized))
    && (!fromDate.value || item.tanggal >= fromDate.value)
    && (!toDate.value || item.tanggal <= toDate.value)
    && (ownerFilter.value === 'all' || item.owner === ownerFilter.value)
    && (typeFilter.value === 'all' || (typeFilter.value === 'masuk' ? item.Kredit_Debit > 0 : item.Kredit_Debit < 0))
    && targetMatch;
}));
const filteredSummary = computed(() => filtered.value.reduce((result, item) => {
  if (item.Kredit_Debit > 0) result.masuk += item.Kredit_Debit;
  else result.keluar += Math.abs(item.Kredit_Debit);
  return result;
}, { masuk: 0, keluar: 0 }));

function ensureBudgetSelection() {
  const current = events.value.find((event) => event.id === selectedEventId.value);
  if (!current) {
    const first = events.value[0];
    selectedEventId.value = first?.id ?? null;
    selectedSubId.value = first?.sub_events[0]?.id ?? null;
    expandedGroupIds.value = first?.sub_events[0]?.groups[0] ? [first.sub_events[0].groups[0].id] : [];
    return;
  }
  if (!current.sub_events.some((sub) => sub.id === selectedSubId.value)) {
    const firstSub = current.sub_events[0];
    selectedSubId.value = firstSub?.id ?? null;
    expandedGroupIds.value = firstSub?.groups[0] ? [firstSub.groups[0].id] : [];
  }
}

async function refresh() {
  pageError.value = '';
  try {
    const [newSummary, newEvents, newTransactions] = await Promise.all([
      tabunganService.getSummary(), tabunganService.getBudgetEvents(), tabunganService.getTransactions(),
    ]);
    summary.value = newSummary;
    events.value = newEvents;
    transactions.value = newTransactions;
    localMode.value = isSavingsLocal();
    ensureBudgetSelection();
    if (!events.value.some((event) => event.id === transactionForm.value.target_id)) {
      transactionForm.value.target_id = activeEvent.value?.id || events.value[0]?.id || 0;
    }
    if (detailItemId.value !== null) {
      if (!detailInfo.value) detailItemId.value = null;
      else detailForm.value.total_price = String(detailInfo.value.item.total_price);
    }
  } catch (error: any) {
    pageError.value = error?.message || 'Data tabungan belum dapat dimuat.';
  } finally { loading.value = false; }
}
onMounted(refresh);

watch(modalKind, () => { actionError.value = ''; });

function selectEvent(event: BudgetEvent) {
  selectedEventId.value = event.id;
  const firstSub = event.sub_events[0];
  selectedSubId.value = firstSub?.id ?? null;
  expandedGroupIds.value = firstSub?.groups[0] ? [firstSub.groups[0].id] : [];
  actionError.value = '';
}
function selectSub(sub: BudgetSubEvent) {
  selectedSubId.value = sub.id;
  expandedGroupIds.value = sub.groups[0] ? [sub.groups[0].id] : [];
}
function toggleGroup(id: number) {
  expandedGroupIds.value = expandedGroupIds.value.includes(id)
    ? expandedGroupIds.value.filter((value) => value !== id)
    : [...expandedGroupIds.value, id];
}
function setTransactionType(type: SavingsType) {
  transactionForm.value.type = type;
  if (type === 'masuk' && transactionForm.value.owner === 'split_50_50') transactionForm.value.owner = 'vian';
}
function applyRange(preset: string) {
  range.value = preset;
  const now = new Date();
  const iso = dateOnly;
  if (preset === 'all') { fromDate.value = ''; toDate.value = ''; }
  if (preset === 'month') { fromDate.value = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-01`; toDate.value = today(); }
  if (preset === '30days') { const start = new Date(now); start.setDate(start.getDate() - 29); fromDate.value = iso(start); toDate.value = today(); }
  if (preset === 'year') { fromDate.value = `${now.getFullYear()}-01-01`; toDate.value = today(); }
  if (preset === 'custom') { fromDate.value ||= today(); toDate.value ||= today(); }
}

function openTransaction(item?: SavingsTransaction) {
  editingId.value = item?.id_transaksi ?? null;
  editingTransaction.value = item ?? null;
  const fallbackTarget = activeEvent.value?.id || events.value[0]?.id || 0;
  const itemTarget = item?.target_id && events.value.some((event) => event.id === Number(item.target_id))
    ? Number(item.target_id)
    : fallbackTarget;
  transactionForm.value = item ? {
    type: (item.Kredit_Debit < 0 ? 'keluar' : 'masuk') as SavingsType,
    owner: item.owner || 'vian',
    amount: String(Math.abs(item.Kredit_Debit)),
    date: item.tanggal,
    target_id: itemTarget,
    description: item.Keterangan,
  } : { type: 'masuk', owner: 'vian', amount: '', date: today(), target_id: fallbackTarget, description: '' };
  modalKind.value = 'transaction';
}
function openTargetFromSummary(targetId: number) {
  const event = events.value.find((row) => row.id === targetId);
  tab.value = 'budget';
  if (event) selectEvent(event);
}
function openEvent(event?: BudgetEvent) {
  editingId.value = event?.id ?? null;
  eventForm.value = { name: event?.name || '', description: event?.description || '' };
  modalKind.value = 'event';
}
function openSubEvent(sub?: BudgetSubEvent) {
  editingId.value = sub?.id ?? null;
  subEventForm.value = { name: sub?.name || '' };
  modalKind.value = 'subevent';
}
function openGroup(group?: BudgetGroup) {
  editingId.value = group?.id ?? null;
  groupForm.value = { name: group?.name || '' };
  modalKind.value = 'group';
}
function openItem(group?: BudgetGroup) {
  const groups = activeSub.value?.groups || [];
  if (!groups.length) { openGroup(); return; }
  editingId.value = null;
  itemForm.value = { group_id: group?.id || groups[0].id, name: '', total_price: '', notes: '' };
  modalKind.value = 'item';
}
function openDetail(id: number) {
  detailItemId.value = id;
  const info = detailInfo.value;
  actionError.value = '';
  if (info) detailForm.value = { name: info.item.name, total_price: String(info.item.total_price), notes: info.item.notes || '' };
}
function closeDetail() {
  if (busy.value) return;
  detailItemId.value = null;
  actionError.value = '';
}
function openPayment(payment?: BudgetPayment) {
  const item = detailItem.value;
  if (!item) return;
  editingId.value = payment?.id ?? null;
  paymentForm.value = {
    item_id: item.id,
    owner: payment?.owner || 'vian',
    amount: payment ? String(payment.amount) : '',
    payment_date: payment?.payment_date || today(),
    note: payment?.note || '',
  };
  actionError.value = '';
  modalKind.value = 'payment';
}
function findPaymentItem(transaction: SavingsTransaction) {
  for (const event of events.value) {
    for (const sub of event.sub_events) {
      for (const group of sub.groups) {
        for (const item of group.items) {
          if (item.payments.some((payment) => String(payment.linked_transaction_id) === String(transaction.id_transaksi))) return item;
        }
      }
    }
  }
  return null;
}
function openBudgetTransactionItem(transaction: SavingsTransaction) {
  const item = findPaymentItem(transaction);
  if (item) openDetail(item.id);
}

function askConfirm(title: string, message: string, action: () => Promise<void>) {
  confirmTitle.value = title; confirmMessage.value = message; confirmAction = action; actionError.value = ''; confirmOpen.value = true;
}
async function runConfirm() {
  if (!confirmAction) return;
  confirmBusy.value = true; actionError.value = '';
  try {
    await confirmAction();
    confirmOpen.value = false;
    await refresh();
  } catch (error: any) {
    actionError.value = error?.message || 'Aksi belum berhasil.';
  } finally { confirmBusy.value = false; }
}

async function saveDetail() {
  const info = detailInfo.value;
  if (!info) return;
  busy.value = true; actionError.value = '';
  try {
    await tabunganService.saveBudgetItem({
      id: info.item.id, group_id: info.group.id,
      name: detailForm.value.name.trim(), total_price: number(detailForm.value.total_price), notes: detailForm.value.notes.trim(),
    });
    await refresh();
    if (detailItem.value) {
      detailForm.value = { name: detailItem.value.name, total_price: String(detailItem.value.total_price), notes: detailItem.value.notes || '' };
    }
  } catch (error: any) {
    actionError.value = error?.message || 'Perubahan item belum berhasil disimpan.';
  } finally { busy.value = false; }
}

async function submitModal() {
  busy.value = true; actionError.value = '';
  let createdEventId: number | null = null;
  let createdSubId: number | null = null;
  let createdGroupId: number | null = null;
  let createdItemGroupId: number | null = null;
  try {
    if (modalKind.value === 'transaction') {
      const amount = number(transactionForm.value.amount);
      const targetId = Number(transactionForm.value.target_id);
      if (!transactionForm.value.description.trim() || amount <= 0) throw new Error('Isi keterangan dan nominal lebih dari nol.');
      if (!targetId) throw new Error('Pilih Target Tabungan terlebih dahulu.');
      await tabunganService.saveTransaction({
        id_transaksi: editingId.value ? String(editingId.value) : undefined,
        type: transactionForm.value.type, owner: transactionForm.value.owner, amount, target_id: targetId,
        tanggal: transactionForm.value.date, Keterangan: transactionForm.value.description.trim(),
      });
    } else if (modalKind.value === 'event') {
      const saved = await tabunganService.saveBudgetEvent({
        id: editingId.value ? Number(editingId.value) : undefined,
        name: eventForm.value.name, description: eventForm.value.description.trim(),
      });
      if (!editingId.value) createdEventId = saved.id;
    } else if (modalKind.value === 'subevent') {
      if (!activeEvent.value) throw new Error('Event tidak ditemukan.');
      const saved = await tabunganService.saveBudgetSubEvent({
        id: editingId.value ? Number(editingId.value) : undefined,
        target_id: activeEvent.value.id, name: subEventForm.value.name,
      });
      if (!editingId.value) createdSubId = saved.id;
    } else if (modalKind.value === 'group') {
      if (!activeSub.value) throw new Error('Sub-acara tidak ditemukan.');
      const saved = await tabunganService.saveBudgetGroup({
        id: editingId.value ? Number(editingId.value) : undefined,
        sub_event_id: activeSub.value.id, name: groupForm.value.name,
      });
      if (!editingId.value) createdGroupId = saved.id;
    } else if (modalKind.value === 'item') {
      const groupId = itemForm.value.group_id;
      await tabunganService.saveBudgetItem({
        id: editingId.value ? Number(editingId.value) : undefined,
        group_id: groupId, name: itemForm.value.name, total_price: number(itemForm.value.total_price), notes: itemForm.value.notes.trim(),
      });
      createdItemGroupId = groupId;
    } else if (modalKind.value === 'payment') {
      await tabunganService.saveBudgetPayment({
        id: editingId.value ? Number(editingId.value) : undefined,
        item_id: paymentForm.value.item_id, owner: paymentForm.value.owner,
        amount: number(paymentForm.value.amount), payment_date: paymentForm.value.payment_date, note: paymentForm.value.note.trim(),
      });
    }
    modalKind.value = null;
    await refresh();
    if (createdEventId && events.value.some((event) => event.id === createdEventId)) {
      selectEvent(events.value.find((event) => event.id === createdEventId)!);
    }
    if (createdSubId && activeEvent.value) {
      const sub = activeEvent.value.sub_events.find((row) => row.id === createdSubId);
      if (sub) selectSub(sub);
    }
    if (createdGroupId && !expandedGroupIds.value.includes(createdGroupId)) expandedGroupIds.value.push(createdGroupId);
    if (createdItemGroupId && !expandedGroupIds.value.includes(createdItemGroupId)) expandedGroupIds.value.push(createdItemGroupId);
  } catch (error: any) {
    actionError.value = error?.message || 'Data belum berhasil disimpan.';
  } finally { busy.value = false; }
}

function askDeleteTransaction(item: SavingsTransaction) {
  askConfirm('Hapus transaksi?', `Transaksi “${item.Keterangan}” akan dihapus.`, async () => { await tabunganService.deleteTransaction(item.id_transaksi); });
}
function askDeleteEvent(event: BudgetEvent) {
  askConfirm('Hapus event?', `Event “${event.name}” hanya dapat dihapus jika semua sub-acara, grup, dan item di dalamnya sudah dihapus.`, async () => { await tabunganService.deleteBudgetEvent(event.id); });
}
function askDeleteSubEvent(sub: BudgetSubEvent) {
  askConfirm('Hapus sub-acara?', `Sub-acara “${sub.name}” hanya dapat dihapus jika semua grup dan item di dalamnya sudah dihapus.`, async () => { await tabunganService.deleteBudgetSubEvent(sub.id); });
}
function askDeleteGroup(group: BudgetGroup) {
  askConfirm('Hapus grup?', `Grup “${group.name}” hanya dapat dihapus jika semua item di dalamnya sudah dihapus.`, async () => { await tabunganService.deleteBudgetGroup(group.id); });
}
function askDeleteItem(item: { id: number; name: string }) {
  askConfirm('Hapus item anggaran?', `Item “${item.name}” hanya dapat dihapus jika belum memiliki pembayaran.`, async () => {
    await tabunganService.deleteBudgetItem(item.id);
    if (detailItemId.value === item.id) detailItemId.value = null;
  });
}
function askDeletePayment(payment: BudgetPayment) {
  askConfirm('Hapus pembayaran?', `Pembayaran ${rupiah(payment.amount)} oleh ${ownerName(payment.owner)} akan dihapus beserta transaksi terkait di Riwayat.`, async () => { await tabunganService.deleteBudgetPayment(payment.id); });
}

function ownerName(owner: SavingsOwner | string) { return owner === 'split_50_50' ? 'Bagi Rata 50/50' : owner === 'vio' ? 'Vio' : 'Vian'; }
function splitDetail(item: SavingsTransaction) {
  const amount = Math.abs(item.Kredit_Debit); const left = Math.floor(amount / 2); const right = amount - left;
  return `-${rupiah(left)} Vian · -${rupiah(right)} Vio`;
}
</script>

<template>
  <div class="savings-page">
    <header class="savings-heading">
      <div>
        <h2><i class="bi bi-wallet2" aria-hidden="true"></i> Tabungan</h2>
        <p>Kelola Tabungan Bersama Vian &amp; Vio</p>
      </div>
    </header>

    <div v-if="pageError" class="alert alert-danger py-2" role="alert">
      {{ pageError }} <button class="btn btn-sm btn-outline-danger ms-2" type="button" @click="refresh">Coba lagi</button>
    </div>
    <p v-if="localMode" class="info-banner" role="status">Mode lokal: data disimpan di browser ini dan tidak disinkronkan otomatis ke server.</p>
    <div v-if="loading" class="text-center py-5" role="status"><span class="spinner-border spinner-border-sm text-primary me-2"></span>Memuat tabungan…</div>

    <template v-else>
      <nav class="savings-tabs" role="tablist" aria-label="Sub-tab Tabungan">
        <button type="button" role="tab" :aria-selected="tab === 'summary'" @click="tab = 'summary'">Ringkasan</button>
        <button type="button" role="tab" :aria-selected="tab === 'budget'" @click="tab = 'budget'">Budget &amp; Target</button>
        <button type="button" role="tab" :aria-selected="tab === 'history'" @click="tab = 'history'">Riwayat</button>
      </nav>

      <section v-if="tab === 'summary'" class="savings-content" role="tabpanel">
        <article class="savings-card savings-hero">
          <span class="eyebrow">Total Saldo Gabungan</span>
          <strong class="money-large">{{ rupiah(summary?.total_saldo_gabungan || 0) }}</strong>
          <div class="hero-totals"><span>Masuk <b>{{ signedRupiah(summary?.total_masuk || 0) }}</b></span><span>Keluar <b>{{ signedRupiah(-(summary?.total_keluar || 0)) }}</b></span></div>
        </article>

        <div class="partner-grid">
          <article v-for="person in [{ name: 'Vian', data: summary?.vian }, { name: 'Vio', data: summary?.vio }]" :key="person.name" class="savings-card partner-card">
            <span class="eyebrow">{{ person.name }}</span><strong class="partner-total">{{ rupiah(person.data?.saldo || 0) }}</strong>
            <div class="partner-line income"><span>Masuk</span><b>{{ signedRupiah(person.data?.masuk || 0) }}</b></div>
            <div class="partner-line expense"><span>Keluar</span><b>{{ signedRupiah(-(person.data?.keluar || 0)) }}</b></div>
          </article>
        </div>

        <article class="savings-card progress-card">
          <div class="card-title-row"><h3>Total Terkumpul</h3><span class="soft-badge">Dana bersama</span></div>
          <strong class="progress-amount">{{ rupiah(summary?.total_terkumpul || 0) }} <span>/ {{ rupiah(targetTotal) }}</span></strong>
          <div class="progress-track" role="progressbar" :aria-valuenow="summary?.persentase_tercapai || 0" aria-valuemin="0" aria-valuemax="100" :aria-label="`Progres tabungan ${summary?.persentase_tercapai || 0} persen`"><span :style="{ width: `${summary?.persentase_tercapai || 0}%` }"></span></div>
          <p class="progress-copy"><b>{{ summary?.persentase_tercapai || 0 }}% tercapai</b> · butuh {{ rupiah(summary?.sisa_kebutuhan || 0) }} lagi.</p>
          <p class="helper-copy">Pembayaran item budget memotong Saldo pemilik tanpa menurunkan Total Terkumpul. Penarikan di luar target tetap menurunkannya.</p>
          <div class="reconcile-row"><span>Sudah Terbayar di Budget</span><b>{{ rupiah(summary?.total_actual_budget || 0) }}</b></div>
        </article>

        <section class="per-target-section" aria-labelledby="per-target-heading">
          <div class="card-title-row"><h3 id="per-target-heading">Ringkasan per Target</h3><span class="soft-badge">{{ targetSummaries.length }} target</span></div>
          <p v-if="targetSummaries.length === 0" class="empty-state">Belum ada target tabungan.</p>
          <button v-for="target in targetSummaries" :key="target.target_id" type="button" class="savings-card target-summary-card" :aria-label="`Buka Budget & Target ${target.name}`" @click="openTargetFromSummary(target.target_id)">
            <header class="target-summary-head">
              <div class="target-summary-title">
                <strong>{{ target.name }}</strong>
                <small>Total Terkumpul {{ rupiah(target.total_terkumpul || 0) }} / {{ rupiah(target.total_target || 0) }}</small>
              </div>
              <span class="target-pct-badge">{{ target.persentase_tercapai || 0 }}% tercapai</span>
            </header>
            <div class="progress-track target-progress" role="progressbar" :aria-valuenow="target.persentase_tercapai || 0" aria-valuemin="0" aria-valuemax="100" :aria-label="`Progres target ${target.name} ${target.persentase_tercapai || 0} persen`"><span :style="{ width: `${target.persentase_tercapai || 0}%` }"></span></div>
            <div class="target-metric-grid">
              <div><span>Saldo Tersisa</span><b>{{ rupiah(target.total_saldo_gabungan || 0) }}</b></div>
              <div><span>Vian</span><b>{{ rupiah(target.vian?.saldo || 0) }}</b></div>
              <div><span>Vio</span><b>{{ rupiah(target.vio?.saldo || 0) }}</b></div>
              <div><span>Terbayar Budget</span><b class="paid-text">{{ rupiah(target.total_actual_budget || 0) }}</b></div>
              <div><span>Total Target</span><b>{{ rupiah(target.total_target || 0) }}</b></div>
            </div>
            <small class="target-progress-note">{{ target.persentase_tercapai || 0 }}% tercapai · butuh {{ rupiah(target.sisa_kebutuhan || 0) }} lagi</small>
          </button>
        </section>

        <button class="primary-action" type="button" @click="openTransaction()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Catat Transaksi</button>
        <section class="recent-section" aria-labelledby="recent-heading">
          <div class="card-title-row"><h3 id="recent-heading">Transaksi Terbaru</h3><button class="text-action" type="button" @click="tab = 'history'">Lihat semua riwayat <span aria-hidden="true">→</span></button></div>
          <p v-if="recent.length === 0" class="empty-state">Belum ada transaksi tersimpan.</p>
          <article v-for="item in recent" :key="item.id_transaksi" class="transaction-card">
            <div class="transaction-symbol" :class="item.Kredit_Debit >= 0 ? 'is-income' : 'is-expense'"><i :class="item.Kredit_Debit >= 0 ? 'bi bi-arrow-down-left' : 'bi bi-arrow-up-right'" aria-hidden="true"></i></div>
            <div class="transaction-main">
              <strong>{{ item.Keterangan }}</strong>
              <small>{{ item.tanggal }} · {{ item.Kategori }}</small>
              <div class="badge-row">
                <span v-if="isBudgetTransaction(item)" class="budget-badge">Budget • {{ item.Kategori }}</span>
                <span v-else class="manual-badge" :class="item.Kredit_Debit < 0 ? 'is-withdrawal' : 'is-income'">{{ item.Kredit_Debit < 0 ? 'Luar Target' : 'Umum' }}</span>
                <span class="target-badge">{{ targetName(item.target_id) }}</span>
                <span class="owner-badge" :class="item.owner === 'split_50_50' ? 'is-split' : ''">{{ ownerName(item.owner) }}</span>
              </div>
            </div>
            <div class="transaction-side">
              <b :class="item.Kredit_Debit >= 0 ? 'income-text' : 'expense-text'">{{ signedRupiah(item.Kredit_Debit) }}</b>
              <div class="row-actions">
                <button v-if="isBudgetTransaction(item)" type="button" aria-label="Kelola pembayaran di detail item" title="Kelola di detail item" @click="openBudgetTransactionItem(item)"><i class="bi bi-box-arrow-up-right" aria-hidden="true"></i></button>
                <template v-else><button type="button" aria-label="Edit transaksi" @click="openTransaction(item)"><i class="bi bi-pencil" aria-hidden="true"></i></button><button type="button" class="delete-icon" aria-label="Hapus transaksi" @click="askDeleteTransaction(item)"><i class="bi bi-trash3" aria-hidden="true"></i></button></template>
              </div>
            </div>
          </article>
        </section>
      </section>

      <section v-else-if="tab === 'budget'" class="savings-content" role="tabpanel">
        <nav class="event-pills" aria-label="Pilih Event">
          <button v-for="event in events" :key="event.id" type="button" class="event-pill" :class="{ active: event.id === activeEvent?.id }" :aria-pressed="event.id === activeEvent?.id" @click="selectEvent(event)">{{ event.name }}</button>
          <button type="button" class="add-event-pill" @click="openEvent()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Event</button>
        </nav>

        <div v-if="events.length === 0" class="savings-card empty-card">
          <p class="empty-state">Belum ada event atau target anggaran.</p>
          <button class="primary-action" type="button" @click="openEvent()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Tambah Event</button>
        </div>

        <template v-else-if="activeEvent">
          <article class="savings-card event-summary-card">
            <header class="event-head">
              <div class="event-head-text">
                <h3>Budget {{ activeEvent.name }}</h3>
                <p v-if="activeEvent.description">{{ activeEvent.description }}</p>
              </div>
              <div class="row-actions">
                <button type="button" :aria-label="`Edit event ${activeEvent.name}`" @click="openEvent(activeEvent)"><i class="bi bi-pencil" aria-hidden="true"></i></button>
                <button class="delete-icon" type="button" :aria-label="`Hapus event ${activeEvent.name}`" @click="askDeleteEvent(activeEvent)"><i class="bi bi-trash3" aria-hidden="true"></i></button>
              </div>
            </header>
            <div class="event-metrics">
              <div class="metric-block"><span>Total Budget</span><strong>{{ rupiah(activeEvent.total_price) }}</strong></div>
              <div class="metric-block"><span>Sudah Terbayar</span><strong class="paid-figure">{{ rupiah(activeEvent.actual_total) }}</strong><small>Sisa {{ rupiah(Math.max(0, activeEvent.total_price - activeEvent.actual_total)) }}</small></div>
            </div>
            <div class="event-progress">
              <div class="progress-track" role="progressbar" :aria-valuenow="percent(activeEvent.actual_total, activeEvent.total_price)" aria-valuemin="0" aria-valuemax="100" :aria-label="`Progres pembayaran budget ${activeEvent.name}`"><span :style="{ width: `${percent(activeEvent.actual_total, activeEvent.total_price)}%` }"></span></div>
              <div class="event-progress-foot">
                <span class="checklist-badge"><i class="bi bi-check-circle-fill" aria-hidden="true"></i> {{ activeEvent.done_count }} / {{ activeEvent.item_count }} item beres</span>
                <small>Otomatis dari penjumlahan item</small>
              </div>
            </div>
          </article>

          <nav class="subevent-pills" aria-label="Pilih Sub-Acara">
            <button v-for="sub in activeEvent.sub_events" :key="sub.id" type="button" class="subevent-pill" :class="{ active: sub.id === activeSub?.id }" :aria-pressed="sub.id === activeSub?.id" @click="selectSub(sub)">{{ sub.name }}</button>
            <button type="button" class="add-subevent-pill" @click="openSubEvent()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Sub-Acara</button>
          </nav>

          <div v-if="activeSub" class="subevent-toolbar">
            <span><strong>{{ activeSub.name }}</strong> · {{ rupiah(activeSub.total_price) }} · {{ activeSub.done_count }}/{{ activeSub.item_count }} beres</span>
            <div class="row-actions">
              <button type="button" :aria-label="`Edit sub-acara ${activeSub.name}`" @click="openSubEvent(activeSub)"><i class="bi bi-pencil" aria-hidden="true"></i></button>
              <button class="delete-icon" type="button" :aria-label="`Hapus sub-acara ${activeSub.name}`" @click="askDeleteSubEvent(activeSub)"><i class="bi bi-trash3" aria-hidden="true"></i></button>
            </div>
          </div>

          <div v-if="!activeSub" class="savings-card empty-card">
            <p class="empty-state">Event ini belum memiliki sub-acara.</p>
            <button class="outline-action" type="button" @click="openSubEvent()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Tambah Sub-Acara</button>
          </div>

          <div v-else class="group-list">
            <p v-if="activeSub.groups.length === 0" class="empty-state card-empty">Belum ada grup di sub-acara ini. Tambahkan grup untuk mulai mengisi item anggaran.</p>
            <section v-for="group in activeSub.groups" :key="group.id" class="group-section">
              <div class="group-head">
                <button type="button" class="group-toggle" :aria-expanded="expandedGroupIds.includes(group.id)" @click="toggleGroup(group.id)">
                  <i :class="expandedGroupIds.includes(group.id) ? 'bi bi-chevron-down' : 'bi bi-chevron-right'" aria-hidden="true"></i>
                  <span class="group-name">{{ group.name }}</span>
                  <span class="group-meta">{{ rupiah(group.total_price) }} · {{ group.done_count }}/{{ group.items.length }} beres</span>
                </button>
                <div class="row-actions group-actions">
                  <button type="button" :aria-label="`Edit grup ${group.name}`" @click="openGroup(group)"><i class="bi bi-pencil" aria-hidden="true"></i></button>
                  <button class="delete-icon" type="button" :aria-label="`Hapus grup ${group.name}`" @click="askDeleteGroup(group)"><i class="bi bi-trash3" aria-hidden="true"></i></button>
                </div>
              </div>
              <div v-if="expandedGroupIds.includes(group.id)" class="group-body">
                <p v-if="group.items.length === 0" class="empty-state">Belum ada item di grup ini.</p>
                <div v-for="item in group.items" :key="item.id" role="button" tabindex="0" class="budget-item-card" @click="openDetail(item.id)" @keydown.enter.prevent="openDetail(item.id)" @keydown.space.prevent="openDetail(item.id)">
                  <div class="item-row1">
                    <span class="status-icon" :class="'status-' + item.status"><i class="bi" :class="statusIcon(item.status)" aria-hidden="true"></i></span>
                    <strong class="item-name">{{ item.name }}</strong>
                    <span class="item-price" :class="{ muted: item.total_price === 0 }">{{ rupiah(item.total_price) }}<small v-if="item.total_price === 0">Gratis</small></span>
                  </div>
                  <div class="item-row2">
                    <span class="status-chip" :class="'status-' + item.status"><i class="bi" :class="statusIcon(item.status)" aria-hidden="true"></i>{{ statusLabel(item.status) }}</span>
                    <span v-if="item.notes" class="item-notes">{{ item.notes }}</span>
                    <span v-if="item.actual_vian > 0" class="actual-chip">Vian {{ shortRupiah(item.actual_vian) }}</span>
                    <span v-if="item.actual_vio > 0" class="actual-chip">Vio {{ shortRupiah(item.actual_vio) }}</span>
                  </div>
                </div>
                <button type="button" class="inline-add" @click="openItem(group)"><i class="bi bi-plus-lg" aria-hidden="true"></i> Tambah Item</button>
              </div>
            </section>
          </div>

          <div class="budget-actions">
            <button type="button" class="outline-action" :disabled="!activeSub" @click="openGroup()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Tambah Grup</button>
            <button type="button" class="primary-action" :disabled="!activeSub" @click="openItem()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Tambah Item</button>
          </div>
          <aside class="info-banner"><i class="bi bi-info-circle" aria-hidden="true"></i><span>Pembayaran item budget otomatis memotong Saldo Tabungan pemilik tanpa menurunkan % Total Terkumpul. Jika total pembayaran melebihi Total Price, Total Price otomatis ikut naik.</span></aside>
        </template>
      </section>

      <section v-else class="savings-content" role="tabpanel">
        <article class="savings-card filters-card">
          <label class="search-box"><i class="bi bi-search" aria-hidden="true"></i><span class="visually-hidden">Cari keterangan transaksi</span><input v-model="search" type="search" placeholder="Cari keterangan transaksi…"></label>
          <div class="chip-row" aria-label="Rentang tanggal"><button v-for="preset in [{ id: 'all', label: 'Semua' }, { id: 'month', label: 'Bulan Ini' }, { id: '30days', label: '30 Hari' }, { id: 'year', label: 'Tahun Ini' }, { id: 'custom', label: 'Custom' }]" :key="preset.id" type="button" :aria-pressed="range === preset.id" @click="applyRange(preset.id)">{{ preset.label }}</button></div>
          <div v-if="range === 'custom'" class="date-fields"><label>Dari<input v-model="fromDate" type="date"></label><label>Sampai<input v-model="toDate" type="date"></label></div>
        </article>
        <div class="filter-groups">
          <label>Pemilik<select v-model="ownerFilter"><option value="all">Semua</option><option value="vian">Vian</option><option value="vio">Vio</option><option value="split_50_50">Bagi Rata</option></select></label>
          <label>Tipe<select v-model="typeFilter"><option value="all">Semua</option><option value="masuk">Masuk</option><option value="keluar">Keluar</option></select></label>
          <label>Target<select v-model="targetFilter"><option value="all">Semua</option><option v-for="event in events" :key="event.id" :value="String(event.id)">{{ event.name }}</option></select></label>
        </div>
        <article class="savings-card filter-summary"><h3>Ringkasan Filter</h3><div><span>Total Masuk</span><b class="income-text">{{ signedRupiah(filteredSummary.masuk) }}</b></div><div><span>Total Keluar</span><b class="expense-text">{{ signedRupiah(-filteredSummary.keluar) }}</b></div><div class="net-row"><span>Selisih Bersih</span><b :class="filteredSummary.masuk - filteredSummary.keluar >= 0 ? 'income-text' : 'expense-text'">{{ signedRupiah(filteredSummary.masuk - filteredSummary.keluar) }}</b></div></article>
        <button class="primary-action" type="button" @click="openTransaction()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Catat Transaksi</button>
        <div class="transaction-list">
          <p v-if="filtered.length === 0" class="empty-state">Tidak ada transaksi yang cocok dengan filter.</p>
          <article v-for="item in filtered" :key="item.id_transaksi" class="transaction-card">
            <div class="transaction-symbol" :class="item.Kredit_Debit >= 0 ? 'is-income' : 'is-expense'"><i :class="item.Kredit_Debit >= 0 ? 'bi bi-arrow-down-left' : 'bi bi-arrow-up-right'" aria-hidden="true"></i></div>
            <div class="transaction-main">
              <strong>{{ item.Keterangan }}</strong>
              <small>{{ item.tanggal }} · {{ item.Kategori }}</small>
              <div class="badge-row">
                <span v-if="isBudgetTransaction(item)" class="budget-badge">Budget • {{ item.Kategori }}</span>
                <span v-else class="manual-badge" :class="item.Kredit_Debit < 0 ? 'is-withdrawal' : 'is-income'">{{ item.Kredit_Debit < 0 ? 'Luar Target' : 'Umum' }}</span>
                <span class="target-badge">{{ targetName(item.target_id) }}</span>
                <span class="owner-badge" :class="item.owner === 'split_50_50' ? 'is-split' : ''">{{ ownerName(item.owner) }}</span>
              </div>
              <small v-if="item.owner === 'split_50_50' && item.Kredit_Debit < 0" class="split-detail">{{ splitDetail(item) }}</small>
            </div>
            <div class="transaction-side">
              <b :class="item.Kredit_Debit >= 0 ? 'income-text' : 'expense-text'">{{ signedRupiah(item.Kredit_Debit) }}</b>
              <div class="row-actions">
                <button v-if="isBudgetTransaction(item)" type="button" aria-label="Kelola pembayaran di detail item" title="Kelola di detail item" @click="openBudgetTransactionItem(item)"><i class="bi bi-box-arrow-up-right" aria-hidden="true"></i></button>
                <template v-else><button type="button" aria-label="Edit transaksi" @click="openTransaction(item)"><i class="bi bi-pencil" aria-hidden="true"></i></button><button class="delete-icon" type="button" aria-label="Hapus transaksi" @click="askDeleteTransaction(item)"><i class="bi bi-trash3" aria-hidden="true"></i></button></template>
              </div>
            </div>
          </article>
        </div>
      </section>
    </template>

    <div v-if="detailItem && detailInfo && detailOpen" class="savings-overlay detail-overlay" @click.self="!busy && closeDetail()">
      <section ref="detailRef" class="savings-sheet detail-sheet" role="dialog" aria-modal="true" aria-labelledby="detail-title">
        <div class="sheet-handle" aria-hidden="true"></div>
        <header class="sheet-header detail-header">
          <div class="detail-heading">
            <div class="detail-title-row">
              <h2 id="detail-title">{{ detailItem.name }}</h2>
              <span class="status-chip" :class="'status-' + detailItem.status"><i class="bi" :class="statusIcon(detailItem.status)" aria-hidden="true"></i>{{ statusLabel(detailItem.status) }}</span>
            </div>
            <p class="detail-subtitle">{{ detailInfo.event.name }} · {{ detailInfo.sub.name }} · {{ detailInfo.group.name }}</p>
            <p class="detail-target-readonly"><span>Target Tabungan</span><b>{{ detailInfo.event.name }}</b></p>
          </div>
          <button type="button" class="sheet-close" aria-label="Tutup detail item" :disabled="busy" @click="closeDetail"><i class="bi bi-x-lg" aria-hidden="true"></i></button>
        </header>
        <div v-if="actionError" class="alert alert-danger py-2" role="alert">{{ actionError }}</div>
        <div class="detail-body">
          <div class="detail-summary">
            <div class="detail-price-row">
              <label for="detail-price">Total Price</label>
              <div class="detail-price-edit"><span>Rp</span><input id="detail-price" v-model="detailForm.total_price" type="number" min="0" step="1" inputmode="numeric" aria-label="Total Price item"></div>
            </div>
            <div class="detail-split">
              <div><span>Actual Vian</span><strong>{{ rupiah(detailItem.actual_vian) }}</strong></div>
              <div><span>Actual Vio</span><strong>{{ rupiah(detailItem.actual_vio) }}</strong></div>
            </div>
            <div class="detail-progress">
              <div class="progress-track detail-track" role="progressbar" :aria-valuenow="percent(detailItem.actual_total, detailItem.total_price)" aria-valuemin="0" aria-valuemax="100" :aria-label="`Progres pembayaran ${detailItem.name}`"><span class="paid-progress" :style="{ width: `${percent(detailItem.actual_total, detailItem.total_price)}%` }"></span></div>
              <p>Auto-naik jika total pembayaran melebihi Total Price.</p>
            </div>
          </div>

          <div class="detail-fields">
            <label>Nama Item<input v-model="detailForm.name" type="text" placeholder="Nama item anggaran"></label>
            <label>Catatan (Notes)<input v-model="detailForm.notes" type="text" placeholder="Contoh: Beli di toko X, ukuran 12"></label>
            <div v-if="detailItem.total_price === 0 && detailItem.actual_total === 0" class="detail-hint"><i class="bi bi-house-heart" aria-hidden="true"></i><span>Item Rp0 otomatis berstatus Sendiri / Gratis.</span></div>
          </div>

          <section class="payment-section" aria-label="Riwayat Pembayaran">
            <div class="payment-head">
              <h3>Riwayat Pembayaran</h3>
              <button type="button" class="add-pay-btn" @click="openPayment()"><i class="bi bi-plus-lg" aria-hidden="true"></i> Bayar</button>
            </div>
            <p v-if="detailItem.payments.length === 0" class="empty-state">Belum ada pembayaran tercatat.</p>
            <article v-for="payment in detailItem.payments" :key="payment.id" class="payment-card">
              <div class="payment-main">
                <div class="payment-top"><span class="owner-pill">{{ ownerName(payment.owner) }}</span><span class="payment-date">{{ payment.payment_date }}</span></div>
                <span v-if="payment.note" class="payment-note">{{ payment.note }}</span>
              </div>
              <div class="payment-side">
                <strong>{{ rupiah(payment.amount) }}</strong>
                <div class="row-actions">
                  <button type="button" :aria-label="`Edit pembayaran ${ownerName(payment.owner)}`" @click="openPayment(payment)"><i class="bi bi-pencil" aria-hidden="true"></i></button>
                  <button class="delete-icon" type="button" :aria-label="`Hapus pembayaran ${ownerName(payment.owner)}`" @click="askDeletePayment(payment)"><i class="bi bi-trash3" aria-hidden="true"></i></button>
                </div>
              </div>
            </article>
            <p class="payment-info">Pembayaran otomatis memotong Saldo Tabungan pemilik, tanpa menurunkan % Total Terkumpul. Jika total pembayaran melebihi Total Price, Total Price otomatis ikut naik.</p>
          </section>
        </div>
        <footer class="detail-footer">
          <button type="button" class="danger-text-btn" :disabled="busy" @click="askDeleteItem(detailItem)">Hapus Item</button>
          <button type="button" class="primary-action detail-save" :disabled="busy" @click="saveDetail"><span v-if="busy" class="spinner-border spinner-border-sm me-2"></span>{{ busy ? 'Menyimpan…' : 'Simpan Perubahan' }}</button>
        </footer>
      </section>
    </div>

    <div v-if="modalKind" class="savings-overlay modal-overlay" @click.self="!busy && (modalKind = null)">
      <section ref="modalRef" class="savings-sheet" role="dialog" aria-modal="true" aria-labelledby="savings-modal-title">
        <div class="sheet-handle" aria-hidden="true"></div>
        <header class="sheet-header"><h2 id="savings-modal-title">{{ modalTitle }}</h2><button type="button" aria-label="Tutup" :disabled="busy" @click="modalKind = null"><i class="bi bi-x-lg" aria-hidden="true"></i></button></header>
        <div v-if="actionError" class="alert alert-danger py-2" role="alert">{{ actionError }}</div>
        <form class="sheet-form" @submit.prevent="submitModal">
          <template v-if="modalKind === 'transaction'">
            <label>Tipe Transaksi<span class="segmented-field"><button type="button" :aria-pressed="transactionForm.type === 'masuk'" class="income-segment" @click="setTransactionType('masuk')">↙ Masuk</button><button type="button" :aria-pressed="transactionForm.type === 'keluar'" class="expense-segment" @click="setTransactionType('keluar')">↗ Keluar</button></span><small>{{ transactionForm.type === 'masuk' ? 'Uang masuk disimpan ke kantong Target Tabungan yang dipilih.' : 'Penarikan di luar target/pos menurunkan Total Terkumpul pada target sumber.' }}</small></label>
            <label>Target Tabungan
              <template v-if="editingTransaction && isBudgetTransaction(editingTransaction)">
                <input :value="targetName(editingTransaction.target_id)" type="text" readonly aria-readonly="true">
                <small>Target terikat ke item budget dan hanya dapat diubah melalui detail item budget.</small>
              </template>
              <template v-else>
                <select v-model.number="transactionForm.target_id" required>
                  <option :value="0" disabled>Pilih target tabungan…</option>
                  <option v-for="event in events" :key="event.id" :value="event.id">{{ event.name }}</option>
                </select>
                <small>Wajib dipilih agar saldo tercatat di kantong target yang tepat.</small>
              </template>
            </label>
            <label>Pemilik / Aturan Beban<span class="segmented-field owner-segment"><button type="button" :aria-pressed="transactionForm.owner === 'vian'" @click="transactionForm.owner = 'vian'">Vian</button><button type="button" :aria-pressed="transactionForm.owner === 'vio'" @click="transactionForm.owner = 'vio'">Vio</button><button v-if="transactionForm.type === 'keluar'" type="button" :aria-pressed="transactionForm.owner === 'split_50_50'" @click="transactionForm.owner = 'split_50_50'">Bagi Rata 50/50</button></span><small v-if="transactionForm.owner === 'split_50_50'">Memotong saldo Vian 50% &amp; Vio 50%.</small></label>
            <label>Nominal<div class="money-input"><span>Rp</span><input v-model="transactionForm.amount" type="number" inputmode="numeric" min="1" step="1" placeholder="1.000.000" required></div></label>
            <p v-if="transactionForm.type === 'keluar' && transactionForm.owner === 'split_50_50'" class="split-preview" aria-live="polite">Vian −{{ rupiah(Math.floor((number(transactionForm.amount) || 0) / 2)) }} · Vio −{{ rupiah(Math.ceil((number(transactionForm.amount) || 0) / 2)) }}</p>
            <div class="form-columns"><label>Tanggal<input v-model="transactionForm.date" type="date" required></label><label>Kategori<span class="readonly-field">{{ transactionForm.type === 'masuk' ? 'Umum' : 'Luar Target' }}</span></label></div>
            <label>Keterangan<input v-model="transactionForm.description" type="text" placeholder="Contoh: Gaji bulanan atau tarik tunai" required></label>
          </template>
          <template v-else-if="modalKind === 'event'"><label>Nama event / target<input v-model="eventForm.name" type="text" placeholder="Contoh: Lamaran" maxlength="100" required></label><label>Deskripsi<textarea v-model="eventForm.description" rows="3" placeholder="Catatan untuk event ini"></textarea></label></template>
          <template v-else-if="modalKind === 'subevent'"><p class="form-context">Event: <b>{{ activeEvent?.name }}</b></p><label>Nama sub-acara<input v-model="subEventForm.name" type="text" placeholder="Contoh: Acara Utama" maxlength="100" required></label></template>
          <template v-else-if="modalKind === 'group'"><p class="form-context">Sub-acara: <b>{{ activeSub?.name }}</b></p><label>Nama grup kategori<input v-model="groupForm.name" type="text" placeholder="Contoh: VENUE" maxlength="120" required></label></template>
          <template v-else-if="modalKind === 'item'">
            <label>Grup Kategori<select v-model.number="itemForm.group_id" required><option v-for="group in activeSub?.groups || []" :key="group.id" :value="group.id">{{ group.name }}</option></select></label>
            <label>Nama item<input v-model="itemForm.name" type="text" placeholder="Contoh: Dekor" maxlength="150" required></label>
            <label>Total Price<div class="money-input"><span>Rp</span><input v-model="itemForm.total_price" type="number" inputmode="numeric" min="0" step="1" placeholder="0 untuk gratis"></div><small>Isi 0 jika item Sendiri / Gratis.</small></label>
            <label>Catatan (Notes)<input v-model="itemForm.notes" type="text" placeholder="Contoh: Bunga tangan Lamaran"></label>
          </template>
          <template v-else-if="modalKind === 'payment'">
            <p class="form-context">Item: <b>{{ detailItem?.name }}</b></p>
            <label>Pemilik Pembayaran<span class="segmented-field owner-segment"><button type="button" :aria-pressed="paymentForm.owner === 'vian'" @click="paymentForm.owner = 'vian'">Vian</button><button type="button" :aria-pressed="paymentForm.owner === 'vio'" @click="paymentForm.owner = 'vio'">Vio</button></span></label>
            <label>Nominal Pembayaran<div class="money-input"><span>Rp</span><input v-model="paymentForm.amount" type="number" inputmode="numeric" min="1" step="1" placeholder="600.000" required></div></label>
            <div class="form-columns"><label>Tanggal Pembayaran<input v-model="paymentForm.payment_date" type="date" required></label><label>Catatan<input v-model="paymentForm.note" type="text" placeholder="Contoh: DP Cincin"></label></div>
            <p class="payment-form-note"><i class="bi bi-info-circle" aria-hidden="true"></i> Pembayaran otomatis memotong Saldo Tabungan pemilik dan membuat transaksi <b>Keluar</b> di Riwayat, tanpa menurunkan % Total Terkumpul.</p>
          </template>
          <div class="sheet-actions"><button class="outline-action" type="button" :disabled="busy" @click="modalKind = null">Batal</button><button class="primary-action" type="submit" :disabled="busy"><span v-if="busy" class="spinner-border spinner-border-sm me-2"></span>{{ busy ? 'Menyimpan…' : 'Simpan' }}</button></div>
        </form>
      </section>
    </div>

    <div v-if="confirmOpen" class="savings-overlay confirm-overlay" @click.self="!confirmBusy && (confirmOpen = false)"><section ref="confirmRef" class="confirm-sheet" role="dialog" aria-modal="true" aria-labelledby="confirm-title"><h2 id="confirm-title">{{ confirmTitle }}</h2><p>{{ confirmMessage }}</p><p v-if="actionError" class="text-danger" role="alert">{{ actionError }}</p><div class="sheet-actions"><button class="outline-action" type="button" :disabled="confirmBusy" @click="confirmOpen = false">Batal</button><button class="danger-action" type="button" :disabled="confirmBusy" @click="runConfirm">{{ confirmBusy ? 'Memproses…' : 'Hapus' }}</button></div></section></div>
  </div>
</template>

<style scoped>
.savings-page{width:100%;max-width:480px;margin:0 auto;padding:clamp(14px,3vw,24px);color:#111827;--s-border:#e5e7eb;--s-muted:#6b7280;--s-violet:#7c3aed;--s-green:#15803d;--s-red:#dc2626}
.savings-heading{display:flex;justify-content:space-between;align-items:center;margin-bottom:18px}.savings-heading h2{font-size:25px;font-weight:700;letter-spacing:-.02em;margin:0}.savings-heading h2 i{color:var(--s-violet);margin-right:7px}.savings-heading p{margin:4px 0 0;color:var(--s-muted);font-size:14px}
.savings-tabs{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:4px;padding:4px;border-radius:12px;background:#f3f4f6;margin-bottom:16px}.savings-tabs button{border:0;background:transparent;color:#6b7280;min-height:42px;border-radius:9px;font-size:13px;font-weight:600;padding:0 4px}.savings-tabs button[aria-selected=true]{color:#111827;background:#fff;box-shadow:0 1px 3px #11182712}
.savings-content{display:flex;flex-direction:column;gap:14px}.savings-card{background:#fff;border:1px solid var(--s-border);border-radius:16px;padding:16px;box-shadow:0 1px 3px #1118270a}.savings-hero{background:linear-gradient(145deg,#f5f3ff,#fff 70%);border-color:#c4b5fd}.eyebrow{display:block;color:#6b7280;font-size:12px;font-weight:600}.money-large{display:block;font-size:clamp(27px,7vw,32px);font-variant-numeric:tabular-nums;line-height:1.2;margin:8px 0 14px}.hero-totals{display:flex;justify-content:space-between;gap:10px;border-top:1px solid #c4b5fd;padding-top:12px;font-size:12px;color:#6b7280}.hero-totals b{display:block;margin-top:3px;font-size:13px}.income-text,.income b{color:var(--s-green)}.expense-text,.expense b{color:var(--s-red)}.hero-totals span:first-child b{color:#15803d}.hero-totals span:last-child b{color:#dc2626}
.partner-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}.partner-card{padding:14px;min-width:0}.partner-total{display:block;font-size:18px;font-variant-numeric:tabular-nums;margin:7px 0 12px;overflow-wrap:anywhere}.partner-line{display:flex;justify-content:space-between;gap:6px;padding-top:8px;margin-top:7px;border-top:1px solid var(--s-border);font-size:11px;color:#6b7280}.partner-line b{font-size:11px;white-space:nowrap}
.card-title-row{display:flex;align-items:center;justify-content:space-between;gap:10px}.card-title-row h3,.filter-summary h3{font-size:15px;font-weight:650;margin:0}.soft-badge,.owner-badge{display:inline-flex;align-items:center;border-radius:999px;background:#f5f3ff;color:#5b21b6;padding:4px 8px;font-size:10px;font-weight:600;white-space:nowrap}.progress-amount{font-size:18px;display:block;margin:13px 0;font-variant-numeric:tabular-nums}.progress-amount span{font-size:14px;color:#6b7280;font-weight:400}.progress-track{height:8px;background:#f3f4f6;border-radius:999px;overflow:hidden;flex:1}.progress-track span{display:block;height:100%;background:#7c3aed;border-radius:inherit;transition:width .2s}.progress-copy{font-size:13px;margin:10px 0 5px}.progress-copy b{color:#7c3aed}.helper-copy{font-size:12px;line-height:1.45;color:#6b7280;margin:0}.reconcile-row{display:flex;justify-content:space-between;gap:10px;margin-top:12px;padding-top:10px;border-top:1px solid #e5e7eb;font-size:12px;color:#6b7280}.reconcile-row b{color:#15803d;font-variant-numeric:tabular-nums}
.primary-action,.outline-action,.danger-action{min-height:46px;border-radius:11px;padding:10px 14px;display:inline-flex;align-items:center;justify-content:center;gap:7px;font-weight:600;font-size:13px;transition:background .15s,transform .15s}.primary-action{width:100%;border:1px solid #7c3aed;background:#7c3aed;color:white}.primary-action:hover{background:#6d28d9}.primary-action:active,.outline-action:active{transform:translateY(1px)}.outline-action{border:1px solid #e5e7eb;background:#fff;color:#111827}.outline-action:hover{background:#f9fafb}.danger-action{border:1px solid #dc2626;background:#dc2626;color:#fff}.text-action{border:0;background:transparent;color:#7c3aed;font-weight:600;font-size:12px;padding:7px 0}.primary-action:disabled,.outline-action:disabled,.danger-action:disabled{opacity:.55}
.recent-section{display:flex;flex-direction:column;gap:10px}.transaction-card{display:flex;align-items:center;gap:10px;border:1px solid var(--s-border);border-radius:14px;background:#fff;padding:12px;min-width:0}.transaction-symbol{width:38px;height:38px;display:grid;place-items:center;border-radius:10px;flex:none}.transaction-symbol.is-income{background:#e8f8ee;color:#15803d}.transaction-symbol.is-expense{background:#fee2e2;color:#dc2626}.transaction-main{display:flex;flex-direction:column;gap:4px;min-width:0;flex:1}.transaction-main>strong{font-size:13px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.transaction-main small{font-size:11px;color:#6b7280}.owner-badge{align-self:flex-start}.owner-badge.is-split{background:#fef3c7;color:#b45309}.transaction-side{display:flex;flex-direction:column;align-items:flex-end;gap:7px;flex:none}.transaction-side>b{font-size:12px;white-space:nowrap}.row-actions{display:flex;gap:5px}.row-actions button,.contribution-row>button{width:38px;height:38px;display:grid;place-items:center;border-radius:9px;background:#fff;border:1px solid #c4b5fd;color:#7c3aed}.row-actions button.delete-icon,.contribution-row>button.delete-icon{border-color:#fca5a5;color:#dc2626}.empty-state{color:#6b7280;font-size:13px;margin:3px 0}.badge-row{display:flex;align-items:center;flex-wrap:wrap;gap:5px}.budget-badge{display:inline-flex;align-items:center;border-radius:999px;background:#efeafe;color:#6d28d9;padding:4px 8px;font-size:10px;font-weight:700;white-space:nowrap}
.filters-card{display:flex;flex-direction:column;gap:12px}.search-box{height:44px;display:flex;align-items:center;gap:9px;border:1px solid #e5e7eb;border-radius:11px;padding:0 12px;color:#6b7280}.search-box input{border:0;outline:0;width:100%;font-size:14px;min-width:0}.chip-row{display:flex;gap:7px;overflow-x:auto;padding-bottom:2px}.chip-row button{flex:none;min-height:37px;padding:0 12px;border:1px solid #e5e7eb;background:white;border-radius:999px;color:#6b7280;font-size:11px;font-weight:600}.chip-row button[aria-pressed=true]{border-color:#c4b5fd;background:#efeafe;color:#5b21b6}.date-fields,.form-columns{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}.date-fields label,.filter-groups label{display:flex;flex-direction:column;gap:5px;color:#6b7280;font-size:11px;font-weight:600}.date-fields input,.filter-groups select{min-width:0;width:100%;min-height:40px;border:1px solid #e5e7eb;border-radius:9px;padding:7px;background:#fff;color:#111827;font:inherit}.filter-groups{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}.filter-groups select{font-size:12px}.filter-summary{padding:0;overflow:hidden}.filter-summary h3{padding:11px 14px;background:#f9fafb;border-bottom:1px solid #e5e7eb;text-transform:uppercase;letter-spacing:.06em;color:#6b7280;font-size:11px}.filter-summary>div{display:flex;justify-content:space-between;padding:9px 14px;font-size:12px;color:#6b7280}.filter-summary>div b{font-size:12px}.filter-summary .net-row{border-top:1px solid #e5e7eb;color:#111827;font-weight:600}.transaction-list{display:flex;flex-direction:column;gap:10px}
.savings-overlay{position:fixed;inset:0;z-index:1100;background:#11182780;display:flex;align-items:flex-end;justify-content:center;padding:0}.savings-sheet,.confirm-sheet{width:min(100%,540px);max-height:min(92dvh,900px);overflow:auto;background:#fff;border-radius:24px 24px 0 0;padding:10px 18px max(20px,env(safe-area-inset-bottom));box-shadow:0 -10px 40px #11182722}.sheet-handle{height:4px;width:40px;border-radius:99px;background:#d1d5db;margin:2px auto 12px}.sheet-header{display:flex;align-items:center;justify-content:space-between;margin-bottom:15px}.sheet-header h2,.confirm-sheet h2{font-size:19px;font-weight:700;margin:0}.sheet-header button,.sheet-close{width:40px;height:40px;border:1px solid #e5e7eb;background:white;border-radius:10px;flex:none}.sheet-form{display:flex;flex-direction:column;gap:14px}.sheet-form>label,.sheet-form .form-columns>label{display:flex;flex-direction:column;gap:6px;font-size:12px;font-weight:600;color:#111827}.sheet-form input,.sheet-form select,.sheet-form textarea{width:100%;min-height:46px;border:1px solid #e5e7eb;border-radius:11px;padding:10px 12px;background:#fff;color:#111827;font-size:16px;min-width:0}.sheet-form textarea{resize:vertical}.sheet-form small{font-size:11px;font-weight:400;color:#6b7280}.money-input{display:flex;align-items:center;border:1px solid #e5e7eb;border-radius:11px;padding-left:12px}.money-input span{color:#6b7280}.money-input input{border:0;font-size:19px;font-weight:650;font-variant-numeric:tabular-nums}.segmented-field{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:7px}.segmented-field button{min-height:44px;border:1px solid #e5e7eb;background:white;border-radius:10px;color:#6b7280;font-size:12px;font-weight:600}.segmented-field button[aria-pressed=true]{border-color:#c4b5fd;background:#f5f3ff;color:#5b21b6}.segmented-field .income-segment[aria-pressed=true]{border-color:#15803d;background:#e8f8ee;color:#15803d}.segmented-field .expense-segment[aria-pressed=true]{border-color:#dc2626;background:#fee2e2;color:#dc2626}.owner-segment{grid-template-columns:repeat(3,minmax(0,1fr))}.owner-segment button{padding:5px}.sheet-actions{display:grid;grid-template-columns:1fr 1fr;gap:9px;padding-top:5px}.sheet-actions .primary-action{width:100%}.confirm-overlay{z-index:1300;align-items:center;padding:16px}.modal-overlay{z-index:1200}.confirm-sheet{width:min(100%,420px);border-radius:18px;padding:20px}.confirm-sheet p{font-size:13px;color:#6b7280;margin:12px 0 20px}.confirm-sheet .sheet-actions .outline-action,.confirm-sheet .sheet-actions .danger-action{width:100%}.split-preview{background:#fef3c7;color:#92400e;padding:10px;border-radius:10px;font-size:12px;margin:0}.form-context{margin:0;padding:10px 12px;background:#f9fafb;border:1px solid #e5e7eb;border-radius:10px;font-size:12px;color:#6b7280}.payment-form-note{display:flex;gap:8px;align-items:flex-start;margin:0;padding:11px 12px;border-radius:11px;background:#efeaFE;border:1px solid #c4b5fd;color:#5b21b6;font-size:12px;line-height:1.45}.payment-form-note i{flex:none;margin-top:2px}
.event-pills,.subevent-pills{display:flex;align-items:center;gap:8px;overflow-x:auto;padding:2px 1px 4px;scrollbar-width:none}.event-pills::-webkit-scrollbar,.subevent-pills::-webkit-scrollbar{display:none}.event-pill,.subevent-pill,.add-event-pill,.add-subevent-pill{flex:none;min-height:40px;padding:8px 16px;border-radius:999px;font-size:12px;font-weight:600;display:inline-flex;align-items:center;gap:5px;border:1px solid #e5e7eb;background:#fff;color:#374151;transition:background .15s,border-color .15s}.event-pill.active{background:#7c3aed;border-color:#7c3aed;color:#fff}.subevent-pill.active{background:#efeafe;border-color:#c4b5fd;color:#5b21b6}.add-event-pill,.add-subevent-pill{border-style:dashed;color:#6d28d9;background:#fff}.event-summary-card{display:flex;flex-direction:column;gap:14px}.event-head{display:flex;align-items:flex-start;justify-content:space-between;gap:10px}.event-head-text{min-width:0}.event-head h3{font-size:17px;font-weight:700;margin:0}.event-head p{margin:4px 0 0;color:#6b7280;font-size:11px;line-height:1.4}.event-metrics{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}.metric-block{display:flex;flex-direction:column;gap:3px;min-width:0}.metric-block span{font-size:11px;color:#6b7280;font-weight:600}.metric-block strong{font-size:18px;font-weight:700;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}.metric-block .paid-figure{color:#15803d}.metric-block small{font-size:11px;color:#6b7280;font-variant-numeric:tabular-nums}.event-progress{display:flex;flex-direction:column;gap:10px}.progress-track span{background:#7c3aed}.event-progress-foot{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap}.event-progress-foot small{font-size:10px;color:#6b7280}.checklist-badge{display:inline-flex;align-items:center;gap:5px;padding:4px 9px;border-radius:999px;background:#efeafe;color:#6d28d9;font-size:10px;font-weight:700}.subevent-toolbar{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:10px 12px;border:1px solid #e5e7eb;border-radius:12px;background:#f9fafb}.subevent-toolbar>span{font-size:11px;color:#6b7280;min-width:0}.subevent-toolbar strong{color:#111827;font-size:12px}.group-list{display:flex;flex-direction:column;gap:12px}.group-section{display:flex;flex-direction:column;gap:0}.group-head{display:flex;align-items:center;gap:8px;padding:8px 10px;border:1px solid #e5e7eb;border-radius:12px;background:#f9fafb}.group-toggle{display:flex;align-items:center;gap:7px;flex:1;min-width:0;border:0;background:transparent;padding:4px 0;text-align:left;color:#111827}.group-toggle>i{color:#6b7280;flex:none}.group-name{font-size:11px;font-weight:700;letter-spacing:.05em;text-transform:uppercase;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1}.group-meta{font-size:10px;color:#6b7280;font-variant-numeric:tabular-nums;white-space:nowrap;flex:none}.group-actions{gap:4px;flex:none}.group-actions button{width:34px;height:34px}.group-body{display:flex;flex-direction:column;gap:10px;padding-top:10px}.budget-item-card{border:1px solid #e5e7eb;border-radius:14px;background:#fff;padding:12px;display:flex;flex-direction:column;gap:8px;cursor:pointer;transition:background .15s,border-color .15s;outline:none}.budget-item-card:hover,.budget-item-card:focus-visible{border-color:#c4b5fd;background:#fcfbff}.item-row1{display:flex;align-items:center;gap:8px;min-width:0}.status-icon{width:24px;height:24px;border-radius:999px;display:grid;place-items:center;flex:none;font-size:13px}.item-name{font-size:14px;font-weight:600;color:#111827;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1;min-width:0}.item-price{font-size:14px;font-weight:700;color:#111827;font-variant-numeric:tabular-nums;white-space:nowrap;flex:none;display:inline-flex;align-items:baseline;gap:4px}.item-price small{font-size:10px;font-weight:600;color:#6d28d9}.item-price.muted{color:#9ca3af}.item-row2{display:flex;align-items:center;flex-wrap:wrap;gap:6px;padding-left:32px}.status-chip{display:inline-flex;align-items:center;gap:4px;padding:3px 8px;border-radius:999px;font-size:10px;font-weight:700;white-space:nowrap}.status-chip i{font-size:11px}.status-paid{background:#e8f8ee;color:#15803d}.status-dp{background:#fef3c7;color:#b45309}.status-unpaid{background:#f3f4f6;color:#4b5563}.status-self_free{background:#efeafe;color:#6d28d9}.item-notes{font-size:11px;color:#6b7280;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:170px}.actual-chip{display:inline-flex;align-items:center;padding:3px 7px;border-radius:999px;background:#f3f4f6;color:#4b5563;font-size:10px;font-weight:600;font-variant-numeric:tabular-nums;white-space:nowrap}.inline-add{align-self:flex-start;border:0;background:transparent;color:#6d28d9;font-size:12px;font-weight:600;padding:8px 4px;display:inline-flex;align-items:center;gap:5px}.budget-actions{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}.budget-actions .primary-action{width:100%}.card-empty{margin:0}.empty-card{padding:18px;display:flex;flex-direction:column;gap:12px;align-items:flex-start}.info-banner{display:flex;gap:10px;align-items:flex-start;background:#efeaFE;border:1px solid #c4b5fd;border-radius:13px;padding:13px;color:#5b21b6;font-size:12px;line-height:1.5}.info-banner i{font-size:17px;flex:none}
.detail-overlay{z-index:1150}.detail-sheet{display:flex;flex-direction:column;padding-bottom:0}.detail-header{align-items:flex-start;padding-bottom:12px;border-bottom:1px solid #e5e7eb;gap:10px}.detail-heading{min-width:0}.detail-title-row{display:flex;align-items:center;gap:8px;flex-wrap:wrap}.detail-title-row h2{font-size:20px;font-weight:700;margin:0}.detail-subtitle{margin:5px 0 0;font-size:11px;color:#6b7280}.detail-body{padding:16px 0;display:flex;flex-direction:column;gap:16px}.detail-summary{background:#f5f3ff;border:1px solid #c4b5fd;border-radius:16px;padding:16px;display:flex;flex-direction:column;gap:13px}.detail-price-row{display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap}.detail-price-row label{font-size:12px;color:#5b21b6;font-weight:600}.detail-price-edit{display:flex;align-items:center;gap:5px;background:#fff;border:1px solid #c4b5fd;border-radius:10px;padding:5px 10px;min-width:155px}.detail-price-edit span{font-size:13px;color:#6b7280;font-weight:600}.detail-price-edit input{border:0;outline:0;width:100%;min-width:0;font-size:19px;font-weight:700;color:#111827;font-variant-numeric:tabular-nums;background:transparent;padding:2px 0}.detail-split{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;border-top:1px solid #c4b5fd;padding-top:12px}.detail-split>div{display:flex;flex-direction:column;gap:3px}.detail-split span{font-size:11px;color:#5b21b6;font-weight:600}.detail-split strong{font-size:15px;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}.detail-progress{display:flex;flex-direction:column;gap:6px}.detail-track{background:#ddd6fe}.detail-track .paid-progress{background:#15803d}.detail-progress p{margin:0;font-size:11px;color:#6b7280}.detail-fields{display:flex;flex-direction:column;gap:12px}.detail-fields label{display:flex;flex-direction:column;gap:6px;font-size:12px;font-weight:600;color:#111827}.detail-fields input{min-height:46px;border:1px solid #e5e7eb;border-radius:11px;padding:10px 12px;font-size:16px;color:#111827;background:#fff;min-width:0}.detail-hint{display:flex;align-items:center;gap:7px;padding:9px 11px;border-radius:10px;background:#efeafe;color:#5b21b6;font-size:11px;font-weight:500}.payment-section{border-top:1px solid #e5e7eb;padding-top:14px;display:flex;flex-direction:column;gap:11px}.payment-head{display:flex;align-items:center;justify-content:space-between;gap:10px}.payment-head h3{margin:0;font-size:14px;font-weight:700}.add-pay-btn{display:inline-flex;align-items:center;gap:5px;min-height:38px;padding:6px 13px;border-radius:999px;border:1px solid #c4b5fd;background:#efeafe;color:#5b21b6;font-size:12px;font-weight:600}.payment-card{display:flex;align-items:center;justify-content:space-between;gap:10px;border:1px solid #e5e7eb;border-radius:12px;padding:10px 11px;background:#fff}.payment-main{display:flex;flex-direction:column;gap:5px;min-width:0}.payment-top{display:flex;align-items:center;gap:7px;flex-wrap:wrap}.owner-pill{display:inline-flex;align-items:center;padding:3px 8px;border-radius:999px;background:#efeafe;color:#6d28d9;font-size:10px;font-weight:700}.payment-date{font-size:10px;color:#6b7280;font-variant-numeric:tabular-nums}.payment-note{font-size:11px;color:#374151;overflow-wrap:anywhere}.payment-side{display:flex;flex-direction:column;align-items:flex-end;gap:5px;flex:none}.payment-side>strong{font-size:13px;font-variant-numeric:tabular-nums;white-space:nowrap}.payment-side .row-actions{gap:4px}.payment-side .row-actions button{width:34px;height:34px}.payment-info{margin:0;font-size:11px;line-height:1.5;color:#6b7280}.detail-footer{position:sticky;bottom:0;display:flex;align-items:center;gap:10px;padding:12px 0 max(16px,env(safe-area-inset-bottom));border-top:1px solid #e5e7eb;background:#fff}.danger-text-btn{border:0;background:transparent;color:#dc2626;font-size:12px;font-weight:600;padding:10px 6px;min-height:46px;white-space:nowrap}.detail-footer .primary-action{flex:1;width:auto}.savings-page button:focus-visible,.savings-page input:focus-visible,.savings-page select:focus-visible,.savings-page textarea:focus-visible{outline:2px solid #7c3aed;outline-offset:2px}
.manual-badge,.target-badge{display:inline-flex;align-items:center;border-radius:999px;padding:4px 8px;font-size:10px;font-weight:600;white-space:nowrap}
.manual-badge.is-withdrawal{background:#fff7ed;color:#c2410c}.manual-badge.is-income{background:#ecfdf5;color:#047857}
.target-badge{background:#f3f4f6;color:#4b5563}
.per-target-section{display:flex;flex-direction:column;gap:10px}
.per-target-section .card-title-row h3{font-size:15px;font-weight:650;margin:0}
.target-summary-card{display:flex;flex-direction:column;gap:10px;width:100%;text-align:left;font:inherit;color:#111827;cursor:pointer;transition:border-color .15s,box-shadow .15s,transform .15s}
.target-summary-card:hover,.target-summary-card:focus-visible{border-color:#c4b5fd;box-shadow:0 4px 14px #7c3aed14}
.target-summary-card:active{transform:translateY(1px)}
.target-summary-head{display:flex;align-items:flex-start;justify-content:space-between;gap:10px}.target-summary-title{display:flex;flex-direction:column;gap:3px;min-width:0}.target-summary-title strong{font-size:15px;font-weight:700}.target-summary-title small{font-size:11px;color:#6b7280;font-variant-numeric:tabular-nums}.target-pct-badge{flex:none;display:inline-flex;align-items:center;border-radius:999px;background:#efeafe;color:#5b21b6;padding:4px 9px;font-size:10px;font-weight:700;white-space:nowrap}.target-progress{height:6px}.target-progress span{background:#7c3aed}.target-metric-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px 12px}.target-metric-grid>div{display:flex;flex-direction:column;gap:2px;min-width:0}.target-metric-grid span{font-size:10px;color:#6b7280;font-weight:600}.target-metric-grid b{font-size:12px;font-weight:700;color:#111827;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}.target-metric-grid .paid-text{color:#15803d}.target-metric-grid>div:last-child:nth-child(odd){grid-column:1/-1}.target-progress-note{font-size:11px;color:#6b7280;font-variant-numeric:tabular-nums}
.readonly-field{display:flex;align-items:center;min-height:46px;border:1px solid #e5e7eb;border-radius:11px;padding:10px 12px;background:#f9fafb;color:#4b5563;font-size:14px;font-weight:500}.detail-target-readonly{display:flex;align-items:center;gap:6px;margin:7px 0 0;font-size:11px;color:#6b7280}.detail-target-readonly b{color:#5b21b6;font-weight:700}
@media(min-width:700px){.savings-page{padding:24px}.savings-content{gap:16px}.savings-hero{padding:20px}.transaction-card{padding:14px}.savings-overlay{align-items:center;padding:16px}.savings-sheet{border-radius:20px;padding:18px 22px 22px}.sheet-handle{display:none}.detail-footer{padding-bottom:14px}}
@media(max-width:390px){.savings-page{padding:13px}.savings-card{padding:13px}.partner-card{padding:11px}.partner-total{font-size:16px}.partner-line{font-size:10px}.partner-line b{font-size:10px}.transaction-card{gap:7px;padding:10px}.transaction-symbol{width:34px;height:34px}.transaction-side>b{font-size:11px}.filter-groups{grid-template-columns:1fr}.savings-tabs button{font-size:11px;padding:0 3px}.group-meta{font-size:9px}.group-head{padding:7px 8px}.item-row2{padding-left:0}.detail-price-edit{min-width:0;flex:1}.payment-card{align-items:flex-start;flex-direction:column}.payment-side{align-items:flex-start;flex-direction:row;width:100%;justify-content:space-between}.event-metrics{gap:8px}.metric-block strong{font-size:16px}}
@media(prefers-reduced-motion:reduce){.progress-track span,.primary-action,.outline-action,.budget-item-card{transition:none}}
</style>
