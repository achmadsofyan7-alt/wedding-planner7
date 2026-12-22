import Api, { authService } from './api';

export type SavingsOwner = 'vian' | 'vio' | 'split_50_50';
export type SavingsType = 'masuk' | 'keluar';

export interface SavingsTransaction {
  id_transaksi: string;
  id_user?: number | string;
  tanggal: string;
  Keterangan: string;
  Kategori: string;
  Kredit_Debit: number;
  owner: SavingsOwner;
  category_scope: string;
  target_id: number;
}

export interface SavingsItem {
  id: number;
  target_id: number;
  name: string;
  target_vian: number;
  target_vio: number;
  target_total: number;
  contributed_vian: number;
  contributed_vio: number;
  contributions?: SavingsContribution[];
}

export interface SavingsTarget {
  id: number;
  name: string;
  description: string;
  is_default: boolean;
  target_total: number;
  items: SavingsItem[];
}

export interface SavingsContribution {
  id: number;
  item_id: number;
  owner: 'vian' | 'vio';
  amount: number;
  date: string;
  note: string;
}

export interface SavingsSummary {
  vian: { masuk: number; keluar: number; saldo: number };
  vio: { masuk: number; keluar: number; saldo: number };
  total_saldo_gabungan: number;
  total_masuk: number;
  total_keluar: number;
  total_target: number;
  total_terkumpul: number;
  persentase_tercapai: number;
  sisa_kebutuhan: number;
  total_actual_budget?: number;
  target_id?: number | null;
  by_target?: TargetSavingsSummary[];
}

export interface TargetSavingsSummary extends SavingsSummary {
  target_id: number;
  name: string;
  description?: string;
  is_default?: boolean;
}

export type BudgetStatus = 'self_free' | 'paid' | 'dp' | 'unpaid';

export interface BudgetPayment {
  id: number;
  item_id: number;
  owner: 'vian' | 'vio';
  amount: number;
  payment_date: string;
  note: string;
  linked_transaction_id?: number | string | null;
}

export interface BudgetItem {
  id: number;
  group_id: number;
  name: string;
  total_price: number;
  notes: string;
  sort_order: number;
  actual_vian: number;
  actual_vio: number;
  actual_total: number;
  status: BudgetStatus;
  payments: BudgetPayment[];
}

export interface BudgetGroup {
  id: number;
  sub_event_id: number;
  name: string;
  sort_order: number;
  items: BudgetItem[];
  total_price: number;
  actual_total: number;
  done_count: number;
}

export interface BudgetSubEvent {
  id: number;
  target_id: number;
  name: string;
  sort_order: number;
  groups: BudgetGroup[];
  total_price: number;
  actual_total: number;
  done_count: number;
  item_count: number;
}

export interface BudgetEvent {
  id: number;
  name: string;
  description: string;
  is_default: boolean;
  sub_events: BudgetSubEvent[];
  total_price: number;
  actual_total: number;
  done_count: number;
  item_count: number;
}

interface LocalSavings {
  transactions: SavingsTransaction[];
  targets: SavingsTarget[];
  contributions: SavingsContribution[];
  budgetEvents?: BudgetEvent[];
}

const LOCAL_KEY = 'wedding-planner-tabungan-v1';
const DEFAULT_GROUPS = ['VENUE', 'SESERAHAN DAN HANTARAN', 'MAKE UP', 'OUTFIT', 'TRANSPORTASI'];
const env = (import.meta as ImportMeta & { env?: Record<string, string | boolean> }).env;
const forceLocal = String(env?.VITE_USE_LOCAL_STORAGE ?? '').toLowerCase() === 'true';
const isDevelopment = Boolean(env?.DEV);
let usingLocal = forceLocal;

export function isSavingsLocal() {
  return usingLocal;
}

function currentUserId() {
  return authService.getUser()?.id_user ?? authService.getUser()?.id ?? 'shared';
}

function defaultTargets(): SavingsTarget[] {
  return [
    { id: 1, name: 'Lamaran', description: 'Anggaran persiapan acara lamaran', is_default: true, target_total: 0, items: [] },
    { id: 2, name: 'Nikah', description: 'Anggaran persiapan acara pernikahan', is_default: true, target_total: 0, items: [] },
  ];
}

function migrateBudget(data: LocalSavings): BudgetEvent[] {
  const targets = data.targets?.length ? data.targets : defaultTargets();
  let eventCounter = 0;
  let subCounter = 0;
  let groupCounter = 0;
  let itemCounter = 0;
  let paymentCounter = 0;

  return targets.map((target) => {
    const eventId = target.id || ++eventCounter;
    const isLamaran = target.name.toLowerCase() === 'lamaran';
    const sub: BudgetSubEvent = {
      id: ++subCounter,
      target_id: eventId,
      name: 'Acara Utama',
      sort_order: 0,
      groups: [],
      total_price: 0,
      actual_total: 0,
      done_count: 0,
      item_count: 0,
    };
    const groupNames = isLamaran ? DEFAULT_GROUPS : ['UMUM'];
    sub.groups = groupNames.map((name, order) => ({
      id: ++groupCounter,
      sub_event_id: sub.id,
      name,
      sort_order: order,
      items: [],
      total_price: 0,
      actual_total: 0,
      done_count: 0,
    }));

    target.items.forEach((old, index) => {
      const item: BudgetItem = {
        id: old.id || ++itemCounter,
        group_id: sub.groups[0].id,
        name: old.name,
        total_price: old.target_total ?? old.target_vian + old.target_vio,
        notes: '',
        sort_order: index,
        actual_vian: 0,
        actual_vio: 0,
        actual_total: 0,
        status: 'unpaid',
        payments: (data.contributions || [])
          .filter((payment) => payment.item_id === old.id)
          .map((payment) => ({
            id: payment.id || ++paymentCounter,
            item_id: old.id,
            owner: payment.owner,
            amount: payment.amount,
            payment_date: payment.date,
            note: payment.note || '',
            linked_transaction_id: null,
          })),
      };
      sub.groups[0].items.push(item);
    });

    const subEvents: BudgetSubEvent[] = [sub];
    if (isLamaran) {
      subEvents.push({
        id: ++subCounter,
        target_id: eventId,
        name: 'Kunjungan Balik',
        sort_order: 1,
        groups: [],
        total_price: 0,
        actual_total: 0,
        done_count: 0,
        item_count: 0,
      });
    }
    return {
      id: eventId,
      name: target.name,
      description: target.description,
      is_default: target.is_default,
      sub_events: subEvents,
      total_price: 0,
      actual_total: 0,
      done_count: 0,
      item_count: 0,
    };
  });
}

function emptyLocal(): LocalSavings {
  const data: LocalSavings = { transactions: [], targets: defaultTargets(), contributions: [] };
  data.budgetEvents = migrateBudget(data);
  return data;
}

function fallbackTargetId(data: LocalSavings) {
  const fallback = data.targets.find((target) => target.name.trim().toLowerCase() === 'lamaran') || data.targets[0];
  return fallback?.id ?? 1;
}

function normalizeLocalTargets(data: LocalSavings) {
  let changed = false;
  const fallback = fallbackTargetId(data);
  data.transactions = (data.transactions || []).map((transaction) => {
    const numeric = Number(transaction.target_id);
    if (!Number.isInteger(numeric) || numeric <= 0 || !data.targets.some((target) => target.id === numeric)) {
      changed = true;
      return { ...transaction, target_id: fallback };
    }
    if (numeric !== transaction.target_id) {
      changed = true;
      return { ...transaction, target_id: numeric };
    }
    return transaction;
  });
  return changed;
}

function readLocal(): LocalSavings {
  const key = `${LOCAL_KEY}:${currentUserId()}`;
  try {
    const stored = localStorage.getItem(key);
    if (!stored) return emptyLocal();
    const data = JSON.parse(stored) as Partial<LocalSavings>;
    const merged: LocalSavings = {
      ...emptyLocal(),
      ...data,
      targets: data.targets ?? defaultTargets(),
      contributions: data.contributions ?? [],
      transactions: data.transactions ?? [],
    };
    let changed = false;
    if (!merged.budgetEvents) {
      merged.budgetEvents = migrateBudget(merged);
      changed = true;
    }
    if (normalizeLocalTargets(merged) || changed) writeLocal(merged);
    return merged;
  } catch {
    return emptyLocal();
  }
}

function refreshBudget(data: LocalSavings) {
  for (const event of data.budgetEvents || []) {
    let eventTotal = 0;
    let eventActual = 0;
    let done = 0;
    let count = 0;
    for (const sub of event.sub_events) {
      let subTotal = 0;
      let subActual = 0;
      let subDone = 0;
      let subCount = 0;
      for (const group of sub.groups) {
        let groupTotal = 0;
        let groupActual = 0;
        let groupDone = 0;
        for (const item of group.items) {
          item.payments = item.payments || [];
          item.actual_vian = item.payments.filter((p) => p.owner === 'vian').reduce((sum, p) => sum + p.amount, 0);
          item.actual_vio = item.payments.filter((p) => p.owner === 'vio').reduce((sum, p) => sum + p.amount, 0);
          item.actual_total = item.actual_vian + item.actual_vio;
          if (item.actual_total > item.total_price) item.total_price = item.actual_total;
          if (item.total_price === 0 && item.actual_total === 0) item.status = 'self_free';
          else if (item.actual_total >= item.total_price) item.status = 'paid';
          else if (item.actual_total > 0) item.status = 'dp';
          else item.status = 'unpaid';
          groupTotal += item.total_price;
          groupActual += item.actual_total;
          groupDone += Number(item.status === 'paid' || item.status === 'self_free');
        }
        group.total_price = groupTotal;
        group.actual_total = groupActual;
        group.done_count = groupDone;
        subTotal += groupTotal;
        subActual += groupActual;
        subDone += groupDone;
        subCount += group.items.length;
      }
      sub.total_price = subTotal;
      sub.actual_total = subActual;
      sub.done_count = subDone;
      sub.item_count = subCount;
      eventTotal += subTotal;
      eventActual += subActual;
      done += subDone;
      count += subCount;
    }
    event.total_price = eventTotal;
    event.actual_total = eventActual;
    event.done_count = done;
    event.item_count = count;
  }
}

function writeLocal(data: LocalSavings) {
  localStorage.setItem(`${LOCAL_KEY}:${currentUserId()}`, JSON.stringify(data));
}

async function request<T>(action: string, payload: Record<string, unknown> = {}, local?: () => T | Promise<T>): Promise<T> {
  if (usingLocal) {
    if (!local) throw new Error('Operasi ini belum tersedia dalam penyimpanan lokal.');
    return local();
  }
  try {
    const response = await Api.post('', JSON.stringify({ action, id_user: currentUserId(), ...payload }), {
      headers: { 'Content-Type': 'text/plain;charset=utf-8' },
      timeout: 10000,
    });
    if (usingLocal && local) return local();
    if (response.data?.status !== 'success') throw new Error(response.data?.message || 'Respons API tabungan tidak valid.');
    return response.data?.data as T;
  } catch (error: any) {
    const networkUnavailable = Boolean(error?.isAxiosError && (!error?.response || [502, 503, 504].includes(error.response?.status)));
    if (isDevelopment && networkUnavailable && local) {
      usingLocal = true;
      return local();
    }
    if (error?.response?.data?.message) throw new Error(error.response.data.message);
    throw error;
  }
}

function scopeTargetId(value: unknown): number | null {
  if (value === null || value === undefined) return null;
  const text = String(value).trim().toLowerCase();
  if (!text || text === 'all' || text === 'null') return null;
  const id = Number(text);
  return Number.isInteger(id) && id > 0 ? id : null;
}

function computeSummary(data: LocalSavings, targetId: number | null): SavingsSummary {
  const summary: SavingsSummary = {
    vian: { masuk: 0, keluar: 0, saldo: 0 },
    vio: { masuk: 0, keluar: 0, saldo: 0 },
    total_saldo_gabungan: 0,
    total_masuk: 0,
    total_keluar: 0,
    total_target: 0,
    total_terkumpul: 0,
    persentase_tercapai: 0,
    sisa_kebutuhan: 0,
    total_actual_budget: 0,
  };
  const transactions = targetId === null
    ? data.transactions
    : data.transactions.filter((transaction) => Number(transaction.target_id) === targetId);
  for (const transaction of transactions) {
    const amount = Math.abs(Number(transaction.Kredit_Debit) || 0);
    if (transaction.Kredit_Debit >= 0) {
      summary.total_masuk += amount;
      summary[transaction.owner === 'vio' ? 'vio' : 'vian'].masuk += amount;
    } else {
      summary.total_keluar += amount;
      if (transaction.owner === 'split_50_50') {
        summary.vian.keluar += Math.floor(amount / 2);
        summary.vio.keluar += Math.ceil(amount / 2);
      } else {
        summary[transaction.owner === 'vio' ? 'vio' : 'vian'].keluar += amount;
      }
    }
  }
  summary.vian.saldo = summary.vian.masuk - summary.vian.keluar;
  summary.vio.saldo = summary.vio.masuk - summary.vio.keluar;
  summary.total_saldo_gabungan = summary.vian.saldo + summary.vio.saldo;
  if (!data.budgetEvents) data.budgetEvents = migrateBudget(data);
  refreshBudget(data);
  const events = (data.budgetEvents || []).filter((event) => targetId === null || event.id === targetId);
  summary.total_target = events.reduce((total, event) => total + event.total_price, 0);
  const totalActualBudget = events.reduce((total, event) => total + event.actual_total, 0);
  summary.total_actual_budget = totalActualBudget;
  summary.total_terkumpul = summary.total_saldo_gabungan + totalActualBudget;
  summary.persentase_tercapai = summary.total_target > 0
    ? Math.min(100, Math.max(0, Math.round((summary.total_terkumpul / summary.total_target) * 100)))
    : 0;
  summary.sisa_kebutuhan = Math.max(0, summary.total_target - summary.total_terkumpul);
  return summary;
}

function getLocalSummary(data: LocalSavings, value: unknown): SavingsSummary {
  const targetId = scopeTargetId(value);
  if (targetId !== null && !data.targets.some((target) => target.id === targetId)) {
    throw new Error('Target tabungan tidak ditemukan.');
  }
  const summary = computeSummary(data, targetId);
  summary.target_id = targetId;
  summary.by_target = data.targets.map((target) => ({
    ...computeSummary(data, target.id),
    target_id: target.id,
    name: target.name,
    description: target.description,
    is_default: target.is_default,
  }));
  return summary;
}

function refreshTargetTotals(data: LocalSavings) {
  data.targets = data.targets.map((target) => {
    target.items = target.items.map((item) => {
      item.contributed_vian = data.contributions.filter((row) => row.item_id === item.id && row.owner === 'vian').reduce((sum, row) => sum + row.amount, 0);
      item.contributed_vio = data.contributions.filter((row) => row.item_id === item.id && row.owner === 'vio').reduce((sum, row) => sum + row.amount, 0);
      item.target_total = item.target_vian + item.target_vio;
      item.contributions = data.contributions.filter((row) => row.item_id === item.id);
      return item;
    });
    target.target_total = target.items.reduce((sum, item) => sum + item.target_total, 0);
    return target;
  });
}

function localId(rows: Array<{ id?: number; id_transaksi?: string | number }>) {
  return rows.reduce((max, row) => Math.max(max, Number(row.id ?? row.id_transaksi ?? 0)), 0) + 1;
}

function findBudgetItem(events: BudgetEvent[], itemId: number) {
  for (const event of events) {
    for (const sub of event.sub_events) {
      for (const group of sub.groups) {
        const item = group.items.find((row) => row.id === itemId);
        if (item) return { event, sub, group, item };
      }
    }
  }
  return null;
}

function findBudgetPayment(events: BudgetEvent[], paymentId: number) {
  for (const event of events) {
    for (const sub of event.sub_events) {
      for (const group of sub.groups) {
        for (const item of group.items) {
          const payment = item.payments.find((row) => row.id === paymentId);
          if (payment) return { event, sub, group, item, payment };
        }
      }
    }
  }
  return null;
}

function budgetDescription(eventName: string, itemName: string, note: string) {
  const cleanNote = note.trim();
  return `Budget ${eventName} - ${itemName}${cleanNote ? ` · ${cleanNote}` : ''}`;
}

function nextTransactionId(transactions: SavingsTransaction[]) {
  const max = transactions.reduce((value, row) => {
    const numeric = Number(row.id_transaksi);
    return Number.isFinite(numeric) ? Math.max(value, numeric) : value;
  }, 0);
  return String(Math.max(Date.now(), max + 1));
}

function budgetName(value: string, max: number, label: string) {
  const name = (value || '').trim();
  if (!name || name.length > max) throw new Error(`${label} wajib diisi (maksimal ${max} karakter).`);
  return name;
}

function validateAmount(value: number, positive = false) {
  if (!Number.isSafeInteger(value) || value < (positive ? 1 : 0) || value > 9999999999999) {
    throw new Error('Nominal harus bilangan Rupiah bulat yang valid.');
  }
}

function validDate(value: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const date = new Date(`${value}T00:00:00Z`);
  return !Number.isNaN(date.getTime()) && date.toISOString().slice(0, 10) === value;
}

export const tabunganService = {
  getSummary: (targetId?: number | string | null) => {
    const scope = scopeTargetId(targetId);
    return request<SavingsSummary>('get_savings_summary', scope ? { target_id: scope } : {}, () => getLocalSummary(readLocal(), scope));
  },

  async getTargets() {
    return request<SavingsTarget[]>('list_targets', {}, () => {
      const data = readLocal();
      refreshTargetTotals(data);
      writeLocal(data);
      return data.targets;
    });
  },

  async getBudgetEvents() {
    return request<BudgetEvent[]>('list_budget_events', {}, () => {
      const data = readLocal();
      refreshBudget(data);
      writeLocal(data);
      return data.budgetEvents || [];
    });
  },

  async getTransactions(filters: Record<string, string> = {}) {
    const items = await request<SavingsTransaction[]>('list_savings_transactions', filters, () => {
      const data = readLocal();
      return data.transactions.filter((item) => {
        const date = item.tanggal;
        const categoryMatch = !filters.category || filters.category === 'all'
          || (filters.category === 'budget_payment' ? item.category_scope === 'budget_payment' : item.Kategori === filters.category);
        const targetMatch = !filters.target_id || filters.target_id === 'all'
          || String(item.target_id) === String(filters.target_id);
        return (!filters.startDate || date >= filters.startDate)
          && (!filters.endDate || date <= filters.endDate)
          && (!filters.owner || filters.owner === 'all' || item.owner === filters.owner)
          && (!filters.type || filters.type === 'all' || (filters.type === 'masuk' ? item.Kredit_Debit > 0 : item.Kredit_Debit < 0))
          && categoryMatch
          && targetMatch
          && (!filters.search || item.Keterangan.toLowerCase().includes(filters.search.toLowerCase()));
      }).sort((a, b) => b.tanggal.localeCompare(a.tanggal) || Number(b.id_transaksi) - Number(a.id_transaksi));
    });
    return items.map((item) => ({ ...item, id_transaksi: String(item.id_transaksi), Kredit_Debit: Number(item.Kredit_Debit), target_id: Number(item.target_id) }));
  },

  saveTransaction: (payload: Partial<SavingsTransaction> & { type: SavingsType; amount: number; owner: SavingsOwner; category_scope?: string }) => {
    validateAmount(payload.amount, true);
    if (!payload.Keterangan?.trim() || !validDate(payload.tanggal || '')) throw new Error('Isi keterangan dan tanggal yang valid.');
    if (!['vian', 'vio', 'split_50_50'].includes(payload.owner) || (payload.type === 'masuk' && payload.owner === 'split_50_50')) throw new Error('Pemilik transaksi tidak valid.');
    if (!['masuk', 'keluar'].includes(payload.type)) throw new Error('Tipe transaksi tidak valid.');
    const targetId = Number(payload.target_id);
    if (!Number.isInteger(targetId) || targetId <= 0) throw new Error('Target tabungan wajib dipilih.');
    const update = Boolean(payload.id_transaksi);
    return request<SavingsTransaction>(update ? 'update_savings_transaction' : 'create_savings_transaction', { ...payload, target_id: targetId } as Record<string, unknown>, () => {
      const data = readLocal();
      if (!data.targets.some((target) => target.id === targetId)) throw new Error('Target tabungan tidak ditemukan.');
      if (update) {
        const existing = data.transactions.find((row) => row.id_transaksi === payload.id_transaksi);
        if (existing?.category_scope === 'budget_payment') {
          throw new Error('Transaksi pembayaran budget harus diubah melalui detail item budget.');
        }
      }
      const item: SavingsTransaction = {
        id_transaksi: payload.id_transaksi || nextTransactionId(data.transactions),
        tanggal: payload.tanggal || new Date().toISOString().slice(0, 10),
        Keterangan: (payload.Keterangan || '').trim(),
        Kategori: payload.type === 'masuk' ? 'Umum' : 'Luar Target',
        Kredit_Debit: payload.type === 'masuk' ? payload.amount : -payload.amount,
        owner: payload.owner,
        category_scope: payload.type === 'masuk' ? 'umum' : 'luar_target',
        target_id: targetId,
        id_user: currentUserId(),
      };
      data.transactions = update
        ? data.transactions.map((row) => (row.id_transaksi === item.id_transaksi ? item : row))
        : [item, ...data.transactions];
      writeLocal(data);
      return item;
    });
  },

  saveBudgetEvent: (payload: Partial<BudgetEvent> & { name: string }) => request<BudgetEvent>(
    payload.id ? 'update_budget_event' : 'create_budget_event',
    payload as Record<string, unknown>,
    () => {
      const data = readLocal();
      const events = data.budgetEvents || [];
      const name = budgetName(payload.name, 100, 'Nama event');
      if (events.some((row) => row.id !== payload.id && row.name.toLowerCase() === name.toLowerCase())) {
        throw new Error('Nama target sudah digunakan. Pilih nama lain.');
      }
      if (payload.id) {
        const event = events.find((row) => row.id === payload.id);
        if (!event) throw new Error('Event tidak ditemukan.');
        event.name = name;
        event.description = (payload.description || '').trim();
        const target = data.targets.find((row) => row.id === payload.id);
        if (target) {
          target.name = name;
          target.description = (payload.description || '').trim();
        }
        writeLocal(data);
        return event;
      }
      const eventId = localId([...events, ...data.targets]);
      const subId = localId(events.flatMap((row) => row.sub_events));
      const event: BudgetEvent = {
        id: eventId,
        name,
        description: (payload.description || '').trim(),
        is_default: false,
        sub_events: [{
          id: subId,
          target_id: eventId,
          name: 'Acara Utama',
          sort_order: 0,
          groups: [],
          total_price: 0,
          actual_total: 0,
          done_count: 0,
          item_count: 0,
        }],
        total_price: 0,
        actual_total: 0,
        done_count: 0,
        item_count: 0,
      };
      events.push(event);
      data.targets.push({
        id: eventId,
        name,
        description: (payload.description || '').trim(),
        is_default: false,
        target_total: 0,
        items: [],
      });
      writeLocal(data);
      return event;
    },
  ),

  deleteBudgetEvent: (id: number) => request<boolean>('delete_budget_event', { id }, () => {
    const data = readLocal();
    const event = data.budgetEvents?.find((row) => row.id === id);
    if (!event) throw new Error('Event tidak ditemukan.');
    if (event.sub_events.length > 0) throw new Error('Event tidak dapat dihapus karena masih memiliki sub-acara.');
    if (data.transactions.some((row) => Number(row.target_id) === id)
      || data.targets.some((target) => target.id === id && target.items.length > 0)) {
      throw new Error('Event tidak dapat dihapus karena masih memiliki pos atau transaksi terkait.');
    }
    data.budgetEvents = (data.budgetEvents || []).filter((row) => row.id !== id);
    data.targets = data.targets.filter((row) => row.id !== id);
    writeLocal(data);
    return true;
  }),

  saveBudgetSubEvent: (payload: Partial<BudgetSubEvent> & { target_id: number; name: string }) => request<BudgetSubEvent>(
    payload.id ? 'update_budget_sub_event' : 'create_budget_sub_event',
    payload as Record<string, unknown>,
    () => {
      const data = readLocal();
      const events = data.budgetEvents || [];
      const name = budgetName(payload.name, 100, 'Nama sub-acara');
      if (payload.id) {
        for (const event of events) {
          const sub = event.sub_events.find((row) => row.id === payload.id);
          if (sub) {
            sub.name = name;
            writeLocal(data);
            return sub;
          }
        }
        throw new Error('Sub-acara tidak ditemukan.');
      }
      const event = events.find((row) => row.id === payload.target_id);
      if (!event) throw new Error('Event tidak ditemukan.');
      const sub: BudgetSubEvent = {
        id: localId(events.flatMap((row) => row.sub_events)),
        target_id: event.id,
        name,
        sort_order: event.sub_events.length,
        groups: [],
        total_price: 0,
        actual_total: 0,
        done_count: 0,
        item_count: 0,
      };
      event.sub_events.push(sub);
      writeLocal(data);
      return sub;
    },
  ),

  deleteBudgetSubEvent: (id: number) => request<boolean>('delete_budget_sub_event', { id }, () => {
    const data = readLocal();
    for (const event of data.budgetEvents || []) {
      const sub = event.sub_events.find((row) => row.id === id);
      if (sub) {
        if (sub.groups.length > 0) throw new Error('Sub-acara tidak dapat dihapus karena masih memiliki grup.');
        event.sub_events = event.sub_events.filter((row) => row.id !== id);
        writeLocal(data);
        return true;
      }
    }
    throw new Error('Sub-acara tidak ditemukan.');
  }),

  saveBudgetGroup: (payload: Partial<BudgetGroup> & { sub_event_id: number; name: string }) => request<BudgetGroup>(
    payload.id ? 'update_budget_group' : 'create_budget_group',
    payload as Record<string, unknown>,
    () => {
      const data = readLocal();
      const events = data.budgetEvents || [];
      const name = budgetName(payload.name, 120, 'Nama grup');
      if (payload.id) {
        for (const event of events) {
          for (const sub of event.sub_events) {
            const group = sub.groups.find((row) => row.id === payload.id);
            if (group) {
              group.name = name;
              writeLocal(data);
              return group;
            }
          }
        }
        throw new Error('Grup tidak ditemukan.');
      }
      for (const event of events) {
        const sub = event.sub_events.find((row) => row.id === payload.sub_event_id);
        if (sub) {
          const group: BudgetGroup = {
            id: localId(events.flatMap((row) => row.sub_events.flatMap((subRow) => subRow.groups))),
            sub_event_id: sub.id,
            name,
            sort_order: sub.groups.length,
            items: [],
            total_price: 0,
            actual_total: 0,
            done_count: 0,
          };
          sub.groups.push(group);
          writeLocal(data);
          return group;
        }
      }
      throw new Error('Sub-acara tidak ditemukan.');
    },
  ),

  deleteBudgetGroup: (id: number) => request<boolean>('delete_budget_group', { id }, () => {
    const data = readLocal();
    for (const event of data.budgetEvents || []) {
      for (const sub of event.sub_events) {
        const group = sub.groups.find((row) => row.id === id);
        if (group) {
          if (group.items.length > 0) throw new Error('Grup tidak dapat dihapus karena masih memiliki item.');
          sub.groups = sub.groups.filter((row) => row.id !== id);
          writeLocal(data);
          return true;
        }
      }
    }
    throw new Error('Grup tidak ditemukan.');
  }),

  saveBudgetItem: (payload: Partial<BudgetItem> & { group_id: number; name: string; total_price: number; notes?: string }) => request<BudgetItem>(
    payload.id ? 'update_budget_item' : 'create_budget_item',
    payload as Record<string, unknown>,
    () => {
      const data = readLocal();
      const events = data.budgetEvents || [];
      const name = budgetName(payload.name, 150, 'Nama item');
      const totalPrice = Number(payload.total_price);
      validateAmount(totalPrice);
      const notes = (payload.notes || '').trim();
      if (payload.id) {
        const found = findBudgetItem(events, payload.id);
        if (!found) throw new Error('Item tidak ditemukan.');
        found.item.name = name;
        found.item.total_price = totalPrice;
        found.item.notes = notes;
        refreshBudget(data);
        writeLocal(data);
        return found.item;
      }
      for (const event of events) {
        for (const sub of event.sub_events) {
          const group = sub.groups.find((row) => row.id === payload.group_id);
          if (group) {
            const item: BudgetItem = {
              id: localId(events.flatMap((row) => row.sub_events.flatMap((subRow) => subRow.groups.flatMap((groupRow) => groupRow.items)))),
              group_id: group.id,
              name,
              total_price: totalPrice,
              notes,
              sort_order: group.items.length,
              actual_vian: 0,
              actual_vio: 0,
              actual_total: 0,
              status: totalPrice === 0 ? 'self_free' : 'unpaid',
              payments: [],
            };
            group.items.push(item);
            refreshBudget(data);
            writeLocal(data);
            return item;
          }
        }
      }
      throw new Error('Grup tidak ditemukan.');
    },
  ),

  deleteBudgetItem: (id: number) => request<boolean>('delete_budget_item', { id }, () => {
    const data = readLocal();
    const found = findBudgetItem(data.budgetEvents || [], id);
    if (!found) throw new Error('Item tidak ditemukan.');
    if (found.item.payments.length > 0) throw new Error('Item tidak dapat dihapus karena masih memiliki pembayaran.');
    found.group.items = found.group.items.filter((row) => row.id !== id);
    refreshBudget(data);
    writeLocal(data);
    return true;
  }),

  saveBudgetPayment: (payload: Partial<BudgetPayment> & { item_id: number; owner: 'vian' | 'vio'; amount: number; payment_date: string; note?: string }) => request<BudgetPayment>(
    payload.id ? 'update_budget_payment' : 'create_budget_payment',
    payload as Record<string, unknown>,
    () => {
      const amount = Number(payload.amount);
      validateAmount(amount, true);
      if (!['vian', 'vio'].includes(payload.owner)) throw new Error('Pemilik pembayaran harus Vian atau Vio.');
      if (!validDate(payload.payment_date || '')) throw new Error('Tanggal pembayaran tidak valid.');
      const note = (payload.note || '').trim();
      const data = readLocal();
      const events = data.budgetEvents || [];

      if (payload.id) {
        const existing = findBudgetPayment(events, payload.id);
        if (!existing) throw new Error('Pembayaran tidak ditemukan.');
        const { event, item, payment } = existing;
        payment.owner = payload.owner;
        payment.amount = amount;
        payment.payment_date = payload.payment_date;
        payment.note = note;
        const linked = data.transactions.find((row) => String(row.id_transaksi) === String(payment.linked_transaction_id));
        if (linked) {
          linked.tanggal = payment.payment_date;
          linked.Keterangan = budgetDescription(event.name, item.name, payment.note);
          linked.Kategori = event.name;
          linked.Kredit_Debit = -payment.amount;
          linked.owner = payment.owner;
          linked.category_scope = 'budget_payment';
          linked.target_id = event.id;
        } else {
          const txId = nextTransactionId(data.transactions);
          payment.linked_transaction_id = txId;
          data.transactions.unshift({
            id_transaksi: txId,
            id_user: currentUserId(),
            tanggal: payment.payment_date,
            Keterangan: budgetDescription(event.name, item.name, payment.note),
            Kategori: event.name,
            Kredit_Debit: -payment.amount,
            owner: payment.owner,
            category_scope: 'budget_payment',
            target_id: event.id,
          });
        }
        item.payments.sort((a, b) => b.payment_date.localeCompare(a.payment_date) || b.id - a.id);
        refreshBudget(data);
        writeLocal(data);
        return payment;
      }

      const found = findBudgetItem(events, payload.item_id);
      if (!found) throw new Error('Item anggaran tidak ditemukan.');
      const txId = nextTransactionId(data.transactions);
      const payment: BudgetPayment = {
        id: localId(events.flatMap((row) => row.sub_events.flatMap((sub) => sub.groups.flatMap((group) => group.items.flatMap((item) => item.payments))))),
        item_id: found.item.id,
        owner: payload.owner,
        amount,
        payment_date: payload.payment_date,
        note,
        linked_transaction_id: txId,
      };
      found.item.payments.push(payment);
      found.item.payments.sort((a, b) => b.payment_date.localeCompare(a.payment_date) || b.id - a.id);
      data.transactions.unshift({
        id_transaksi: txId,
        id_user: currentUserId(),
        tanggal: payment.payment_date,
        Keterangan: budgetDescription(found.event.name, found.item.name, payment.note),
        Kategori: found.event.name,
        Kredit_Debit: -payment.amount,
        owner: payment.owner,
        category_scope: 'budget_payment',
        target_id: found.event.id,
      });
      refreshBudget(data);
      writeLocal(data);
      return payment;
    },
  ),

  deleteBudgetPayment: (id: number) => request<boolean>('delete_budget_payment', { id }, () => {
    const data = readLocal();
    const found = findBudgetPayment(data.budgetEvents || [], id);
    if (!found) throw new Error('Pembayaran tidak ditemukan.');
    data.transactions = data.transactions.filter((row) => String(row.id_transaksi) !== String(found.payment.linked_transaction_id));
    found.item.payments = found.item.payments.filter((row) => row.id !== id);
    refreshBudget(data);
    writeLocal(data);
    return true;
  }),

  deleteTransaction: (id: string) => request<boolean>('delete_savings_transaction', { id_transaksi: id }, () => {
    const data = readLocal();
    const existing = data.transactions.find((row) => row.id_transaksi === id);
    if (existing?.category_scope === 'budget_payment') {
      throw new Error('Transaksi pembayaran budget harus dihapus melalui detail item budget.');
    }
    data.transactions = data.transactions.filter((row) => row.id_transaksi !== id);
    writeLocal(data);
    return true;
  }),

  saveTarget: (payload: Partial<SavingsTarget> & { name: string }) => {
    const name = (payload.name || '').trim();
    if (!name || name.length > 100) throw new Error('Isi nama target (maksimal 100 karakter).');
    const update = Boolean(payload.id);
    return request<SavingsTarget>(update ? 'update_target' : 'create_target', { ...payload, name } as Record<string, unknown>, () => {
      const data = readLocal();
      if (data.targets.some((target) => target.id !== payload.id && target.name.toLowerCase() === name.toLowerCase())) {
        throw new Error('Nama target sudah digunakan. Pilih nama lain.');
      }
      if (update) {
        data.targets = data.targets.map((target) => (target.id === payload.id ? { ...target, name, description: payload.description || '' } : target));
      } else {
        data.targets.push({ id: localId(data.targets), name, description: payload.description || '', is_default: false, target_total: 0, items: [] });
      }
      writeLocal(data);
      return data.targets.find((target) => target.id === (payload.id || data.targets[data.targets.length - 1].id))!;
    });
  },

  deleteTarget: (id: number) => request<boolean>('delete_target', { id }, () => {
    const data = readLocal();
    const target = data.targets.find((row) => row.id === id);
    const targetItemIds = new Set((target?.items || []).map((item) => item.id));
    if (target?.items.length
      || data.contributions.some((row) => targetItemIds.has(row.item_id))
      || data.transactions.some((row) => Number(row.target_id) === id || row.category_scope === `target:${id}`)
      || (data.budgetEvents || []).some((event) => event.id === id && (event.sub_events.length > 0 || event.item_count > 0))) {
      throw new Error('Target tidak dapat dihapus karena masih memiliki pos, budget, atau transaksi terkait.');
    }
    data.targets = data.targets.filter((row) => row.id !== id);
    data.budgetEvents = (data.budgetEvents || []).filter((event) => event.id !== id);
    writeLocal(data);
    return true;
  }),

  saveItem: (payload: Partial<SavingsItem> & { target_id: number; name: string; target_vian: number; target_vio: number }) => {
    validateAmount(payload.target_vian);
    validateAmount(payload.target_vio);
    if (!payload.name.trim() || payload.name.length > 120) throw new Error('Isi nama pos (maksimal 120 karakter).');
    const update = Boolean(payload.id);
    return request<SavingsItem>(update ? 'update_target_item' : 'create_target_item', payload as Record<string, unknown>, () => {
      const data = readLocal();
      const target = data.targets.find((row) => row.id === payload.target_id || row.items.some((item) => item.id === payload.id));
      if (!target) throw new Error('Target tidak ditemukan.');
      const item: SavingsItem = {
        id: payload.id || localId(data.targets.flatMap((row) => row.items)),
        target_id: target.id,
        name: payload.name.trim(),
        target_vian: payload.target_vian,
        target_vio: payload.target_vio,
        target_total: payload.target_vian + payload.target_vio,
        contributed_vian: 0,
        contributed_vio: 0,
        contributions: data.contributions.filter((row) => row.item_id === payload.id),
      };
      target.items = update ? target.items.map((row) => (row.id === item.id ? item : row)) : [...target.items, item];
      refreshTargetTotals(data);
      writeLocal(data);
      return item;
    });
  },

  deleteItem: (id: number) => request<boolean>('delete_target_item', { id }, () => {
    const data = readLocal();
    if (data.contributions.some((row) => row.item_id === id)) throw new Error('Pos tidak dapat dihapus karena masih memiliki setoran terkait.');
    data.targets.forEach((target) => {
      target.items = target.items.filter((item) => item.id !== id);
    });
    refreshTargetTotals(data);
    writeLocal(data);
    return true;
  }),

  saveContribution: (payload: Partial<SavingsContribution> & { item_id: number; owner: 'vian' | 'vio'; amount: number; date: string }) => {
    validateAmount(payload.amount, true);
    if (!validDate(payload.date) || !['vian', 'vio'].includes(payload.owner)) throw new Error('Pemilik atau tanggal setoran tidak valid.');
    const update = Boolean(payload.id);
    return request<SavingsContribution>(update ? 'update_contribution' : 'create_contribution', payload as Record<string, unknown>, () => {
      const data = readLocal();
      if (!data.targets.some((target) => target.items.some((item) => item.id === payload.item_id))) {
        throw new Error('Pos tidak ditemukan.');
      }
      const row: SavingsContribution = {
        id: payload.id || localId(data.contributions),
        item_id: payload.item_id,
        owner: payload.owner,
        amount: payload.amount,
        date: payload.date,
        note: payload.note || '',
      };
      data.contributions = update ? data.contributions.map((item) => (item.id === row.id ? row : item)) : [...data.contributions, row];
      refreshTargetTotals(data);
      writeLocal(data);
      return row;
    });
  },

  deleteContribution: (id: number) => request<boolean>('delete_contribution', { id }, () => {
    const data = readLocal();
    data.contributions = data.contributions.filter((row) => row.id !== id);
    refreshTargetTotals(data);
    writeLocal(data);
    return true;
  }),
};
