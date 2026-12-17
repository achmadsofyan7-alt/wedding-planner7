import axios from 'axios';
import Cookies from 'js-cookie';

// Sesuai frontend/env:
// - Production (Vercel): default ke '/api' (Serverless Function)
// - Local dev: default ke 'http://localhost:8080/api' (Backend Golang)
// - Jika VITE_API_URL diset (mis. Apps Script /exec atau server lain), nilai tersebut diprioritaskan.
const DEFAULT_API_URL = import.meta.env.PROD
    ? '/api'
    : 'http://localhost:8080/api';

const Api = axios.create({
    baseURL: (import.meta.env.VITE_API_URL || DEFAULT_API_URL).trim(),
});

Api.interceptors.response.use((response) => {
    if (typeof response.data === 'string') {
        try {
            response.data = JSON.parse(response.data);
        } catch (_) {}
    }
    return response;
});

const jsonPlainHeaders = {
    'Content-Type': 'text/plain;charset=utf-8'
};

export interface ApiResponse<T = any> {
    status: 'success' | 'error';
    message?: string;
    data?: T;
}

export interface User {
    id_user?: string | number;
    id?: string | number;
    name: string;
    role?: string;
    username: string;
}

export interface LoginCredentials {
    username: string;
    password: string;
}

export interface RegisterPayload {
    name: string;
    username: string;
    password: string;
}

export const authService = {
    async login(credentials: LoginCredentials) {
        const response = await Api.post('', JSON.stringify({
            action: 'login',
            username: credentials.username,
            password: credentials.password
        }), {
            headers: jsonPlainHeaders
        });

        if (response.data && response.data.status === 'success') {
            Cookies.set('token', response.data.token, {
                expires: 1
            });
            Cookies.set('user', JSON.stringify(response.data.user), { expires: 1 });
        }
        return response.data;
    },

    async register(payload: RegisterPayload) {
        const response = await Api.post('', JSON.stringify({
            action: 'register',
            name: payload.name,
            username: payload.username,
            password: payload.password
        }), {
            headers: jsonPlainHeaders
        });

        if (response.data && response.data.status === 'success' && response.data.token && response.data.user) {
            Cookies.set('token', response.data.token, {
                expires: 1
            });
            Cookies.set('user', JSON.stringify(response.data.user), { expires: 1 });
        }
        return response.data;
    },

    logout() {
        Cookies.remove('token');
        Cookies.remove('user');
    },

    getUser(): User | null {
        const user = Cookies.get('user');
        if (!user) return null;
        try {
            const parsed = JSON.parse(user);
            if (!parsed.id_user && (parsed.id || parsed.username)) {
                parsed.id_user = parsed.id || parsed.username;
            }
            return parsed;
        } catch {
            return null;
        }
    },

    isAuthenticated() {
        return !!Cookies.get('token');
    }
};

export interface RencanaItem {
    id: string | number;
    id_user?: string | number;
    TugasRencana: string;
    tgl_deadline: string;
    status: 'selesai' | 'pending';
}

export const rencanaService = {
    async getRencana(idUser?: string | number): Promise<RencanaItem[]> {
        const user = authService.getUser();
        const uid = idUser ?? user?.id_user;

        const normalizeItems = (items: any[]): RencanaItem[] => {
            if (!Array.isArray(items)) return [];
            return items.map((item: any) => ({
                id: item.id !== undefined && item.id !== null ? item.id : Date.now(),
                id_user: item.id_user !== undefined && item.id_user !== null ? item.id_user : (item.idUser || ''),
                TugasRencana: item.TugasRencana || item.tugas_rencana || item['Tugas Rencana'] || item.tugas || item.rencana || '',
                tgl_deadline: item.tgl_deadline || item.deadline || item['Target'] || item.tanggal || '',
                status: (item.status === 'selesai' || item.status === 'Selesai' || item.status === true) ? 'selesai' : 'pending'
            }));
        };

        const extractData = (res: any): RencanaItem[] => {
            let resData = res?.data;
            if (typeof resData === 'string') {
                try { resData = JSON.parse(resData); } catch (_) {}
            }
            if (resData && resData.status === 'success' && Array.isArray(resData.data)) {
                return normalizeItems(resData.data);
            }
            return [];
        };

        try {
            const response = await Api.post('', JSON.stringify({
                action: 'getRencana',
                id_user: uid,
                username: user?.username
            }), {
                headers: jsonPlainHeaders
            });
            const list = extractData(response);
            if (list.length > 0 || !uid) {
                return list;
            }
        } catch (e) {
            console.warn('POST getRencana error, mencoba fallback GET...', e);
        }

        // Legacy Apps Script deployments may reject POST bodies; fall back to GET.
        try {
            const response = await Api.get('', {
                params: uid ? { id_user: uid } : {}
            });
            const list = extractData(response);
            if (list.length > 0) {
                return list;
            }
        } catch (err) {
            console.warn('GET getRencana error:', err);
        }

        // Legacy rows may store username or omit id_user, so retry unfiltered and match client-side.
        try {
            const fallbackResponse = await Api.post('', JSON.stringify({
                action: 'getRencana'
            }), {
                headers: jsonPlainHeaders
            });
            const allList = extractData(fallbackResponse);
            if (allList.length > 0) {
                if (!uid) return allList;
                const uidStr = String(uid).trim().toLowerCase();
                const unameStr = String(user?.username || '').trim().toLowerCase();

                const matched = allList.filter(item => {
                    const itemUid = String(item.id_user || '').trim().toLowerCase();
                    return itemUid === uidStr || (unameStr && itemUid === unameStr) || itemUid === '';
                });

                return matched.length > 0 ? matched : allList;
            }
        } catch (_) {}

        return [];
    },

    async addRencana(payload: { TugasRencana: string; tgl_deadline?: string; id_user?: string | number }) {
        const uid = payload.id_user ?? authService.getUser()?.id_user;
        const response = await Api.post('', JSON.stringify({
            action: 'addRencana',
            TugasRencana: payload.TugasRencana,
            tgl_deadline: payload.tgl_deadline || '',
            id_user: uid
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    },

    async updateStatusRencana(id: string | number, status: 'selesai' | 'pending') {
        const response = await Api.post('', JSON.stringify({
            action: 'updateStatusRencana',
            id: id,
            status: status
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    },

    async deleteRencana(id: string | number) {
        const response = await Api.post('', JSON.stringify({
            action: 'deleteRencana',
            id: id
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    }
};

export interface Transaksi {
    id_transaksi?: string;
    id_user?: string | number;
    tanggal: string;
    Keterangan: string;
    Kategori: string;
    Kredit_Debit: number | string;
}

export const transaksiService = {
    async getTransaksi(idUser?: string | number): Promise<Transaksi[]> {
        const uid = idUser ?? authService.getUser()?.id_user;
        const response = await Api.post('', JSON.stringify({
            action: 'getTransaksi',
            id_user: uid
        }), {
            headers: jsonPlainHeaders
        });
        if (response.data && response.data.status === 'success') {
            return response.data.data ?? [];
        }
        return [];
    },

    async addTransaksi(payload: Omit<Transaksi, 'id_transaksi'>) {
        const uid = payload.id_user ?? authService.getUser()?.id_user;
        const response = await Api.post('', JSON.stringify({
            action: 'addTransaksi',
            ...payload,
            id_user: uid
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    },

    async updateTransaksi(payload: Partial<Transaksi> & { id_transaksi: string }) {
        const response = await Api.post('', JSON.stringify({
            action: 'updateTransaksi',
            ...payload
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    },

    async deleteTransaksi(id_transaksi: string) {
        const response = await Api.post('', JSON.stringify({
            action: 'deleteTransaksi',
            id_transaksi
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    }
};

export interface Tamu {
    id?: string;
    id_user?: string | number;
    nama_tamu: string;
    kategori: string;
    kontak: string;
    konfirmasi: 'Hadir' | 'Tidak Hadir' | 'Pending';
}

export const TamuServices = {
    async getTamu(idUser?: string | number): Promise<Tamu[]> {
        const uid = idUser ?? authService.getUser()?.id_user;
        const response = await Api.post('', JSON.stringify({
            action: 'getTamu',
            id_user: uid
        }), {
            headers: jsonPlainHeaders
        });
        if (response.data && response.data.status === 'success') {
            return response.data.data ?? [];
        }
        return [];
    },

    async addTamu(payload: Omit<Tamu, 'id'>) {
        const uid = payload.id_user ?? authService.getUser()?.id_user;
        const response = await Api.post('', JSON.stringify({
            action: 'addTamu',
            ...payload,
            id_user: uid
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    },

    async updateTamu(payload: Partial<Tamu> & { id: string }) {
        const response = await Api.post('', JSON.stringify({
            action: 'updateTamu',
            ...payload
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    },

    async deleteTamu(id: string) {
        const response = await Api.post('', JSON.stringify({
            action: 'deleteTamu',
            id
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    }
};

export interface Pengantin {
    id?: string;
    id_user?: string | number;
    calon_pengantin_pria: string;
    calon_pengantin_wanita: string;
    tanggal_pernikahan: string;
    Lokasi: string;
}

export const pengantinService = {
    async getPengantin(idUser?: string | number): Promise<Pengantin | null> {
        const uid = idUser ?? authService.getUser()?.id_user;
        const response = await Api.post('', JSON.stringify({
            action: 'getPengantin',
            id_user: uid
        }), {
            headers: jsonPlainHeaders
        });
        if (response.data && response.data.status === 'success') {
            if (Array.isArray(response.data.data)) {
                return response.data.data[0] || null;
            }
            return response.data.data || null;
        }
        return null;
    },

    async savePengantin(payload: Pengantin) {
        const uid = payload.id_user ?? authService.getUser()?.id_user;
        const response = await Api.post('', JSON.stringify({
            action: 'savePengantin',
            ...payload,
            id_user: uid
        }), {
            headers: jsonPlainHeaders
        });
        return response.data;
    }
};

export const akunService = pengantinService;

export default Api;
