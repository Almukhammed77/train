const API_BASE = window.location.hostname === 'localhost'
  ? 'http://localhost:8080'
  : '/api-gateway';  // через nginx proxy

const api = {

  async register(data) {
    return req('POST', '/auth/register', data);
  },
  async login(email, password) {
    return req('POST', '/auth/login', { email, password });
  },
  async refreshToken(refreshToken) {
    return req('POST', '/auth/refresh', { refresh_token: refreshToken });
  },
  async logout(refreshToken) {
    return req('POST', '/auth/logout', { refresh_token: refreshToken });
  },
  async getMe() {
    return req('GET', '/auth/me');
  },


  async getStations() {
    return req('GET', '/trains/stations');
  },
  async searchRoutes(from, to, date, passengers = 1) {
    const q = new URLSearchParams({ from, to, date, passengers });
    return req('GET', `/trains/routes/search?${q}`);
  },
  async getRoute(id) {
    return req('GET', `/trains/routes/${id}`);
  },
  async getCars(routeId) {
    return req('GET', `/trains/routes/${routeId}/cars`);
  },
  async getSeats(routeId) {
    return req('GET', `/trains/routes/${routeId}/seats`);
  },


  async createOrder(routeId, items) {
    return req('POST', '/orders/create', { route_id: routeId, items });
  },
  async getOrder(id) {
    return req('GET', `/orders/${id}`);
  },
  async getUserOrders() {
    return req('GET', '/orders/my');
  },
  async cancelOrder(id) {
    return req('POST', `/orders/${id}/cancel`);
  },


  async processPayment(orderId, amount, method) {
    return req('POST', '/payments/process', { order_id: orderId, amount, method });
  },
  async getPaymentHistory(limit = 20, offset = 0) {
    return req('GET', `/payments/history?limit=${limit}&offset=${offset}`);
  },


  async getNotifications() {
    return req('GET', '/notifications/my');
  },
};

async function req(method, path, body) {
  const token = localStorage.getItem('access_token');
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const opts = { method, headers };
  if (body) opts.body = JSON.stringify(body);

  try {
    const res = await fetch(API_BASE + path, opts);
    const data = await res.json();


    if (res.status === 401 && localStorage.getItem('refresh_token')) {
      const refreshed = await tryRefresh();
      if (refreshed) {
        headers['Authorization'] = `Bearer ${localStorage.getItem('access_token')}`;
        const retry = await fetch(API_BASE + path, { method, headers, body: opts.body });
        return await retry.json();
      } else {
        authState.logout();
        return { error: 'Session expired', success: false };
      }
    }
    return data;
  } catch (err) {
    console.error('[api]', err);
    return { error: 'Network error', success: false };
  }
}

async function tryRefresh() {
  const refreshToken = localStorage.getItem('refresh_token');
  if (!refreshToken) return false;
  try {
    const res = await fetch(API_BASE + '/auth/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
    const data = await res.json();
    if (data.access_token) {
      localStorage.setItem('access_token', data.access_token);
      localStorage.setItem('refresh_token', data.refresh_token);
      return true;
    }
  } catch {}
  return false;
}
