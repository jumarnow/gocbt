import axios from 'axios';

const api = axios.create({
  baseURL: '/api',
  withCredentials: true,
  headers: {
    Accept: 'application/json',
    'Content-Type': 'application/json',
  },
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('cbt_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error.response?.status;
    const code = error.response?.data?.code;
    const message = error.response?.data?.message;

    if (status === 401 && code === 'SESSION_CONFLICT') {
      localStorage.removeItem('cbt_token');
      localStorage.setItem('cbt_session_kicked', message || 'Akun Anda telah login di perangkat lain.');
      window.location.href = '/';
      return Promise.reject(error);
    }

    if (status === 401 && !window.location.pathname.match(/^\/($|login$)/)) {
      localStorage.removeItem('cbt_token');
      window.location.href =
        window.location.pathname.startsWith('/superadmin') ||
        window.location.pathname.startsWith('/admin') ||
        window.location.pathname.startsWith('/guru')
          ? '/login'
          : '/';
    }

    if (status === 403 && (code === 'SUBSCRIPTION_EXPIRED' || code === 'SCHOOL_INACTIVE')) {
      window.dispatchEvent(new CustomEvent('cbt:subscription-expired', { detail: message }));
    }

    return Promise.reject(error);
  }
);

export default api;
