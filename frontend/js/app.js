let state = {
  currentRoute: null,
  cars: [],
  selectedSeats: [],
  selectedPayment: 'card',
  currentOrderId: null,
  currentStep: 1,
};


const authState = {
  user: null,
  isLoggedIn() { return !!localStorage.getItem('access_token'); },
  setUser(user, tokens) {
    this.user = user;
    localStorage.setItem('access_token',  tokens.access_token);
    localStorage.setItem('refresh_token', tokens.refresh_token);
    updateNavAuth();
  },
  logout() {
    this.user = null;
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    updateNavAuth();
    showPage('home');
  }
};


document.addEventListener('DOMContentLoaded', async () => {

  const today = new Date().toISOString().split('T')[0];
  document.getElementById('depart-date').value = today;
  document.getElementById('depart-date').min = today;

  await loadStations();

  updatePopularRoutes();


  if (authState.isLoggedIn()) {
    const me = await api.getMe();
    if (me && me.id) {
      authState.user = me;
      updateNavAuth();
    }
  }
});


async function loadStations() {

  const fallback = [
    { id: 'ast',  name: 'Астана', city: 'Астана' },
    { id: 'alm',  name: 'Алматы-1',            city: 'Алматы' },
    { id: 'shm',  name: 'Шымкент',             city: 'Шымкент' },
    { id: 'akt',  name: 'Актобе',              city: 'Актобе' },
    { id: 'krd',  name: 'Қарағанды',           city: 'Қарағанды' },
    { id: 'kzl',  name: 'Қызылорда',           city: 'Қызылорда' },
    { id: 'trt',  name: 'Тараз',               city: 'Тараз' },
    { id: 'smk',  name: 'Семей',               city: 'Семей' },
    { id: 'pav',  name: 'Павлодар',            city: 'Павлодар' },
    { id: 'uko',  name: 'Өскемен',             city: 'Өскемен' },
    { id: 'kst',  name: 'Қостанай',            city: 'Қостанай' },
    { id: 'atb',  name: 'Атырау',              city: 'Атырау' },
    { id: 'pet',  name: 'Петропавл',           city: 'Петропавл' },
    { id: 'akt2', name: 'Ақтау',               city: 'Ақтау' },
    { id: 'tld',  name: 'Талдықорған',         city: 'Талдықорған' },
    { id: 'zhn',  name: 'Жаңаөзен',            city: 'Жаңаөзен' },
    { id: 'zhb',  name: 'Жезқазған',           city: 'Жезқазған' },
    { id: 'blt',  name: 'Балқаш',              city: 'Балқаш' },
  ];

  let stations = [...fallback];
  try {
    const data = await api.getStations();
    if (data && data.stations && data.stations.length > 0) {
      const knownIds    = new Set(fallback.map(s => s.id));
      const knownCities = new Set(fallback.map(s => (s.city||'').toLowerCase()));
      for (const s of data.stations) {
        const cityLower = (s.city || s.name || '').toLowerCase();
        if (!knownIds.has(s.id) && !knownCities.has(cityLower)) {
          stations.push(s);
          knownIds.add(s.id);
          knownCities.add(cityLower);
        }
      }
    }
  } catch {}


  stations.sort((a, b) => (a.city || a.name).localeCompare(b.city || b.name, 'ru'));

  const fromEl = document.getElementById('from-station');
  const toEl   = document.getElementById('to-station');

  stations.forEach(s => {
    const label = s.city || s.name;
    fromEl.appendChild(new Option(label, s.id));
    toEl.appendChild(new Option(label, s.id));
  });
}

function swapStations() {
  const f = document.getElementById('from-station');
  const t = document.getElementById('to-station');
  [f.value, t.value] = [t.value, f.value];
  updatePopularRoutes();
}

function quickSearch(from, to) {
  document.getElementById('from-station').value = from;
  document.getElementById('to-station').value   = to;
  searchRoutes();
  return false;
}


async function searchRoutes() {
  const from = document.getElementById('from-station').value;
  const to   = document.getElementById('to-station').value;
  const date = document.getElementById('depart-date').value;

  if (!from || !to) { showToast('Выберите откуда и куда', 'error'); return; }
  if (from === to)  { showToast('Откуда и куда не могут совпадать', 'error'); return; }

  const results = document.getElementById('results');
  const list    = document.getElementById('routes-list');
  results.classList.add('show');
  list.innerHTML = '<div class="spinner"></div>';


  setTimeout(() => results.scrollIntoView({ behavior: 'smooth', block: 'start' }), 100);

  let routes = [];
  try {
    const data = await api.searchRoutes(from, to, date);
    if (data && data.routes) routes = data.routes;
  } catch {}


  if (routes.length === 0) {
    routes = getDemoRoutes(from, to, date);
  }

  if (routes.length === 0) {
    list.innerHTML = `<div style="text-align:center;padding:60px;color:var(--muted)">
      <div style="font-size:48px;margin-bottom:16px">🚂</div>
      <div style="font-size:18px;font-weight:600">Рейсы не найдены</div>
      <div style="margin-top:8px">Попробуйте изменить дату или маршрут</div>
    </div>`;
    return;
  }

  list.innerHTML = routes.map(renderRouteCard).join('');
}

function renderRouteCard(r) {
  const dep  = formatTime(r.departure_at || r.departureAt);
  const arr  = formatTime(r.arrival_at   || r.arrivalAt);
  const dur  = formatDuration(r.duration_min || r.durationMin || 720);
  const type = (r.train?.type || r.trainType || 'coupe').toLowerCase();
  const typeLabel = { talgo: 'Тальго', lux: 'Люкс', coupe: 'Купе' }[type] || 'Купе';
  const price = r.prices?.econom || r.priceEconom || 8500;
  const seats = r.available_seats ?? r.availableSeats ?? 36;

  const amenities = (r.train?.amenities || r.amenities || [])
      .map(a => ({ wifi:'📶 Wi-Fi', conditioner:'❄️ Кондер', bio_toilet:'🚿 Биотуалет',
        restaurant:'🍽 Ресторан', charging:'🔌 Зарядка' }[a] || a))
      .filter(Boolean).slice(0, 4);

  const stops = (r.stops || []).map(s => s.station?.city || s.city).filter(Boolean);
  const stopsHtml = stops.length
      ? `<div class="text-muted text-sm" style="margin-top:8px">🛑 ${stops.join(' → ')}</div>`
      : '';

  return `
  <div class="route-card" onclick="openBooking('${r.id}')">
    <div>
      <div class="route-time">${dep}</div>
      <div class="route-city">${r.origin?.city || r.originCity || '—'}</div>
    </div>
    <div class="route-duration">
      <div class="route-duration-line">${dur}</div>
      ${stopsHtml}
    </div>
    <div>
      <div class="route-time">${arr}</div>
      <div class="route-city">${r.destination?.city || r.destinationCity || '—'}</div>
    </div>
    <div>
      <div class="train-badge ${type}">${typeLabel}</div>
      <div style="margin-top:8px">
        <div class="train-badge" style="font-size:11px;background:rgba(255,255,255,0.04);border-color:var(--border);color:var(--muted)">
          № ${r.train?.number || r.trainNumber || '—'}
        </div>
      </div>
      ${amenities.length ? `<div class="amenities-row">${amenities.map(a => `<span class="amenity-tag">${a}</span>`).join('')}</div>` : ''}
    </div>
    <div class="route-prices">
      <div class="price-from">от</div>
      <div class="price-amount">${fmt(price)}</div>
      <div class="price-currency">тенге</div>
      <div class="text-muted text-sm" style="margin-top:4px">
        ${seats > 0 ? `✅ ${seats} мест` : '❌ Нет мест'}
      </div>
    </div>
  </div>`;
}


async function openBooking(routeId) {
  if (!authState.isLoggedIn()) {
    showToast('Войдите для покупки билетов', 'error');
    showPage('login');
    return;
  }

  state.currentRoute = null;
  state.selectedSeats = [];
  state.cars = [];
  state.currentStep = 1;

  openModal();
  document.getElementById('seat-map').innerHTML = '<div class="spinner"></div>';
  document.getElementById('car-tabs').innerHTML = '';
  updateSelectedTags();
  setStep(1);


  let route = null, cars = [], seats = [];
  try {
    const [rd, cd] = await Promise.all([api.getRoute(routeId), api.getCars(routeId)]);
    if (rd && rd.id) route = rd;
    if (cd && cd.cars) cars = cd.cars;
  } catch {}


  if (!route) route = getDemoRoute(routeId);
  if (!cars.length) cars = getDemoCars(routeId);

  state.currentRoute = route;
  state.cars = cars;

  const dep = formatTime(route.departure_at || route.departureAt);
  const arr = formatTime(route.arrival_at   || route.arrivalAt);
  document.getElementById('modal-title').textContent =
      `${route.origin?.city || '—'} → ${route.destination?.city || '—'}`;
  document.getElementById('modal-subtitle').textContent =
      `${dep} — ${arr} · ${route.train?.name || ''} · ${formatDuration(route.duration_min || 720)}`;

  renderCarTabs(cars);
  if (cars.length > 0) renderSeatMap(cars[0]);
}

function renderCarTabs(cars) {
  const tabs = document.getElementById('car-tabs');
  tabs.innerHTML = cars.map((car, i) => {
    const classLabel = { coupe: 'Купе', lux: 'Люкс', econom: 'Плацкарт' }[car.class] || car.class;
    return `<div class="car-tab ${i === 0 ? 'active' : ''}" onclick="switchCar(${i}, this)">
      <div>Вагон ${car.number}</div>
      <div class="car-class">${classLabel}</div>
    </div>`;
  }).join('');
}

function switchCar(idx, el) {
  document.querySelectorAll('.car-tab').forEach(t => t.classList.remove('active'));
  el.classList.add('active');
  renderSeatMap(state.cars[idx]);
}

function renderSeatMap(car) {
  const seats = car.seats || [];
  const map = document.getElementById('seat-map');


  const compartments = {};
  seats.forEach(s => {
    const comp = Math.ceil(s.seat_number / 4);
    if (!compartments[comp]) compartments[comp] = [];
    compartments[comp].push(s);
  });

  const catLabels = { disabled: '♿ Для инвалидов', women: '👩 Женское', family: '👨‍👩‍👧 Семейное', standard: '' };

  map.innerHTML = Object.entries(compartments).map(([comp, seats]) => {
    const cat = seats[0]?.category || 'standard';
    const catLabel = catLabels[cat] || '';
    return `
    <div>
      ${catLabel ? `<div class="compartment-label">${catLabel}</div>` : `<div class="compartment-label">Купе ${comp}</div>`}
      <div class="compartment">
        ${seats.sort((a,b) => a.seat_number - b.seat_number).map(s => renderSeat(s)).join('')}
      </div>
    </div>`;
  }).join('');
}

function renderSeat(s) {
  const isSelected = state.selectedSeats.some(x => x.id === s.id);
  const posLabel = { upper: '▲', lower: '▼', side: '↔' }[s.position] || '';

  let cls = 'available';
  if (s.is_occupied || s.isOccupied) cls = 'occupied';
  else if (isSelected) cls = 'selected';
  else if (s.category === 'disabled') cls = 'available disabled-cat';
  else if (s.category === 'women') cls = 'available women-cat';

  const sid = s.id;
  const disabled = (s.is_occupied || s.isOccupied) ? '' : `onclick="selectSeat('${sid}')"`;

  return `<div class="seat ${cls}" ${disabled} title="Место ${s.seat_number} · ${fmt(s.price)} ₸">
    ${s.seat_number}
    <span class="seat-pos">${posLabel}</span>
  </div>`;
}

function toggleSeat(seat) {
  const idx = state.selectedSeats.findIndex(x => x.id === seat.id);

  if (idx !== -1) {
    state.selectedSeats.splice(idx, 1);
  } else {
    if (state.selectedSeats.length >= 4) {
      showToast('Максимум 4 билета за один раз', 'error');
      return;
    }
    state.selectedSeats.push(seat);
  }


  const activeTab = document.querySelector('.car-tab.active');
  if (activeTab) {
    const idx2 = [...document.querySelectorAll('.car-tab')].indexOf(activeTab);
    renderSeatMap(state.cars[idx2]);
  }

  updateSelectedTags();
  updateSeatsTotal();


  document.getElementById('btn-to-passengers').disabled = state.selectedSeats.length === 0;
}

function updateSelectedTags() {
  const el = document.getElementById('selected-tags');
  if (!el) return;
  if (state.selectedSeats.length === 0) {
    el.innerHTML = '<span style="color:var(--muted);font-size:13px">Нажмите на место для выбора</span>';
    return;
  }
  el.innerHTML = state.selectedSeats.map(s => `
    <span class="selected-seat-tag">
      🎫 Место ${s.seat_number} · Вагон ${s.car_number || s.carNumber}
      <button onclick="toggleSeat(${JSON.stringify(s).replace(/"/g,"'").replace(/'/g,'"')})">✕</button>
    </span>`).join('');
}

function updateSeatsTotal() {
  const total = state.selectedSeats.reduce((sum, s) => sum + (s.price || 0), 0);
  document.getElementById('seats-total').textContent = fmt(total) + ' ₸';
}


function goToPassengers() {
  if (state.selectedSeats.length === 0) return;
  setStep(2);

  const forms = document.getElementById('passenger-forms');
  forms.innerHTML = state.selectedSeats.map((seat, i) => `
    <div style="background:var(--surface);border:1px solid var(--border);border-radius:14px;padding:20px;margin-bottom:16px">
      <div style="font-weight:600;margin-bottom:16px;color:var(--gold-lt)">
        🎫 Пассажир ${i + 1} — Место ${seat.seat_number}, Вагон ${seat.car_number || seat.carNumber}
      </div>
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
        <div class="form-group">
          <label class="form-label">Имя</label>
          <input class="form-input" id="p${i}-first" placeholder="Айдана">
        </div>
        <div class="form-group">
          <label class="form-label">Фамилия</label>
          <input class="form-input" id="p${i}-last" placeholder="Сейткали">
        </div>
      </div>
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;margin-top:12px">
        <div class="form-group">
          <label class="form-label">ИИН</label>
          <input class="form-input" id="p${i}-iin" placeholder="000000000000" maxlength="12">
        </div>
        <div class="form-group">
          <label class="form-label">Тип документа</label>
          <select class="form-select" id="p${i}-doctype">
            <option value="passport">Удостоверение личности</option>
            <option value="passport_int">Загранпаспорт</option>
          </select>
        </div>
      </div>
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;margin-top:12px">
        <div class="form-group">
          <label class="form-label">Номер документа</label>
          <input class="form-input" id="p${i}-docno" placeholder="AB1234567">
        </div>
        <div class="form-group">
          <label class="form-label">Телефон</label>
          <input class="form-input" id="p${i}-phone" placeholder="+7 700 000 00 00">
        </div>
      </div>
      <div class="form-group" style="margin-top:12px">
        <label class="form-label">Email</label>
        <input class="form-input" type="email" id="p${i}-email" placeholder="passenger@email.com">
      </div>
    </div>`).join('');
}


async function goToPayment() {

  for (let i = 0; i < state.selectedSeats.length; i++) {
    const first = document.getElementById(`p${i}-first`)?.value?.trim();
    const last  = document.getElementById(`p${i}-last`)?.value?.trim();
    const iin   = document.getElementById(`p${i}-iin`)?.value?.trim();
    if (!first || !last || !iin) {
      showToast(`Заполните данные пассажира ${i + 1}`, 'error');
      return;
    }
    if (iin.length !== 12) {
      showToast(`ИИН пассажира ${i + 1} должен быть 12 цифр`, 'error');
      return;
    }
  }


  showToast('Создаём заказ...', 'info');

  const items = state.selectedSeats.map((seat, i) => ({
    seat_id:  seat.id,
    price:    seat.price,
    passenger: {
      first_name:    document.getElementById(`p${i}-first`)?.value?.trim() || '',
      last_name:     document.getElementById(`p${i}-last`)?.value?.trim()  || '',
      iin:           document.getElementById(`p${i}-iin`)?.value?.trim()   || '',
      document_type: document.getElementById(`p${i}-doctype`)?.value       || 'passport',
      document_no:   document.getElementById(`p${i}-docno`)?.value?.trim() || '',
      phone:         document.getElementById(`p${i}-phone`)?.value?.trim() || '',
      email:         document.getElementById(`p${i}-email`)?.value?.trim() || '',
    }
  }));

  let orderId = 'demo-order-' + Date.now();
  try {
    const res = await api.createOrder(state.currentRoute.id, items);
    if (res && res.order_id) orderId = res.order_id;
  } catch {}

  state.currentOrderId = orderId;

  const total = state.selectedSeats.reduce((s, x) => s + (x.price || 0), 0);
  document.getElementById('payment-total').textContent = fmt(total) + ' ₸';

  setStep(3);
}

function selectPayment(method, el) {
  state.selectedPayment = method;
  document.querySelectorAll('.payment-method').forEach(m => m.classList.remove('active'));
  el.classList.add('active');

  const cardForm = document.getElementById('card-form');
  cardForm.style.display = method === 'card' ? 'block' : 'none';
}

async function processPayment() {
  const btn = document.getElementById('pay-btn');
  btn.disabled = true;
  btn.textContent = '⏳ Обрабатывается...';

  const total = state.selectedSeats.reduce((s, x) => s + (x.price || 0), 0);

  let result = null;
  try {
    result = await api.processPayment(state.currentOrderId, total, state.selectedPayment);
  } catch {}


  if (!result) {
    result = simulatePayment(total);
  }

  btn.disabled = false;
  btn.textContent = '🔒 Оплатить';

  if (result.success || result.status === 'success') {
    closeBookingModal();
    showSuccessScreen(result);
  } else {

    showPaymentError(result.error || result.message || 'Транзакция отклонена банком');
  }
}

function simulatePayment(amount) {

  const count = (parseInt(sessionStorage.getItem('pay_count') || '0') + 1);
  sessionStorage.setItem('pay_count', count);

  if (count % 5 === 0) {
    return {
      success: false,
      status: 'failed',
      error: `Транзакция отклонена банком (платёж #${count}). Попробуйте ещё раз или выберите другой способ оплаты.`,
      payment_count: count,
    };
  }
  return {
    success: true,
    status: 'success',
    transaction_no: `TXN-${count}-${Math.random().toString(36).substr(2,8).toUpperCase()}`,
    amount,
    payment_count: count,
  };
}

function showPaymentError(msg) {
  const note = document.getElementById('payment-note');
  note.innerHTML = `
    <div style="background:rgba(229,62,62,0.1);border:1px solid rgba(229,62,62,0.3);
                border-radius:12px;padding:16px;color:#FC8181;font-size:14px">
      ❌ <strong>Ошибка оплаты:</strong> ${msg}
    </div>`;
  showToast('Платёж не прошёл', 'error');
}

function showSuccessScreen(result) {
  showToast('🎉 Оплата прошла успешно!', 'success');


  const overlay = document.createElement('div');
  overlay.style.cssText = `position:fixed;inset:0;background:rgba(0,0,0,0.8);z-index:300;
    display:flex;align-items:center;justify-content:center;padding:20px`;
  overlay.innerHTML = `
    <div style="background:var(--dark-2);border:1px solid var(--border);border-radius:24px;
                padding:48px;max-width:480px;width:100%;text-align:center">
      <div style="font-size:64px;margin-bottom:16px">🎫</div>
      <h2 style="font-family:'Unbounded',sans-serif;font-size:24px;margin-bottom:8px">Билеты куплены!</h2>
      <p style="color:var(--muted);margin-bottom:24px">Ваши электронные билеты готовы</p>
      <div style="background:var(--surface);border-radius:14px;padding:20px;margin-bottom:24px;text-align:left">
        ${state.selectedSeats.map((s, i) => `
          <div style="padding:8px 0;border-bottom:1px solid var(--border);font-size:14px">
            🎫 Место <strong>${s.seat_number}</strong>, Вагон <strong>${s.car_number || s.carNumber}</strong>
            <span style="float:right;color:var(--gold-lt)">${fmt(s.price)} ₸</span>
          </div>`).join('')}
        <div style="margin-top:12px;display:flex;justify-content:space-between;font-weight:600">
          <span>Итого:</span>
          <span style="color:var(--gold-lt)">${fmt(state.selectedSeats.reduce((s,x)=>s+x.price,0))} ₸</span>
        </div>
      </div>
      ${result.transaction_no ? `<div style="color:var(--muted);font-size:12px;margin-bottom:20px">
        Транзакция: ${result.transaction_no}
      </div>` : ''}
      <button class="btn btn-gold" style="justify-content:center;width:100%"
              onclick="this.closest('div[style*=fixed]').remove()">
        Готово ✓
      </button>
    </div>`;
  document.body.appendChild(overlay);
}


function setStep(n) {
  state.currentStep = n;
  for (let i = 1; i <= 3; i++) {
    const content = document.getElementById(`step-content-${i}`);
    const dot     = document.getElementById(`step-dot-${i}`);
    const label   = document.getElementById(`step-label-${i}`);
    const line    = document.getElementById(`step-line-${i}`);

    if (content) content.style.display = i === n ? 'block' : 'none';
    if (dot) {
      dot.className = `step-dot ${i < n ? 'done' : i === n ? 'active' : ''}`;
      dot.textContent = i < n ? '✓' : i;
    }
    if (label) {
      label.className = `step-label ${i === n ? 'active' : ''}`;
    }
    if (line && i < 3) {
      if (line) line.className = `step-line ${i < n ? 'done' : ''}`;
    }
  }
}


function openModal() {
  document.getElementById('booking-modal').classList.add('open');
  document.body.style.overflow = 'hidden';
}

function closeBookingModal() {
  document.getElementById('booking-modal').classList.remove('open');
  document.body.style.overflow = '';
  state.selectedSeats = [];
}

function closeModal(e) {
  if (e.target.id === 'booking-modal') closeBookingModal();
}


const pages = ['home', 'login', 'register', 'orders', 'history'];

function showPage(name) {
  pages.forEach(p => {
    const el = document.getElementById(`page-${p}`);
    if (el) el.style.display = p === name ? (p === 'login' || p === 'register' ? 'flex' : 'block') : 'none';
  });

  if (name === 'orders')  loadOrders();
  if (name === 'history') loadHistory();
  window.scrollTo(0, 0);
}


async function doLogin() {
  const email    = document.getElementById('login-email').value.trim();
  const password = document.getElementById('login-password').value;
  if (!email || !password) { showToast('Введите email и пароль', 'error'); return; }

  const res = await api.login(email, password);
  if (res && res.access_token) {
    authState.setUser(res.user, res);
    showToast('Добро пожаловать!', 'success');
    showPage('home');
  } else {
    showToast(res?.error || 'Неверный email или пароль', 'error');
  }
}

async function doRegister() {
  const first = document.getElementById('reg-first').value.trim();
  const last  = document.getElementById('reg-last').value.trim();
  const email = document.getElementById('reg-email').value.trim();
  const phone = document.getElementById('reg-phone').value.trim();
  const pass  = document.getElementById('reg-password').value;

  if (!first || !last || !email || !pass) { showToast('Заполните все поля', 'error'); return; }
  if (pass.length < 8) { showToast('Пароль минимум 8 символов', 'error'); return; }

  const res = await api.register({ email, phone, password: pass, first_name: first, last_name: last });
  if (res && res.access_token) {
    authState.setUser(res.user, res);
    showToast('Регистрация успешна!', 'success');
    showPage('home');
  } else {
    showToast(res?.error || 'Ошибка регистрации', 'error');
  }
}

function logout() {
  const rt = localStorage.getItem('refresh_token');
  if (rt) api.logout(rt);
  authState.logout();
  showToast('Вы вышли из системы', 'info');
}

function updateNavAuth() {
  const authEl = document.getElementById('nav-auth');
  const userEl = document.getElementById('nav-user');
  const nameEl = document.getElementById('nav-username');

  if (authState.isLoggedIn()) {
    authEl.style.display = 'none';
    userEl.style.display = 'flex';
    if (authState.user) {
      nameEl.textContent = `${authState.user.first_name || ''} ${authState.user.last_name || ''}`.trim() || authState.user.email;
    }
  } else {
    authEl.style.display = 'flex';
    userEl.style.display = 'none';
  }
}

async function loadOrders() {
  if (!authState.isLoggedIn()) { showPage('login'); return; }
  const el = document.getElementById('orders-list');
  el.innerHTML = '<div class="spinner"></div>';

  let orders = [];
  try {
    const data = await api.getUserOrders();
    if (data && data.orders) orders = data.orders;
  } catch {}

  if (orders.length === 0) {
    el.innerHTML = `<div style="text-align:center;padding:60px;color:var(--muted)">
      <div style="font-size:48px;margin-bottom:16px">🎫</div>
      <div style="font-size:18px;font-weight:600">Заказов пока нет</div>
      <div style="margin-top:8px">Купите первый билет!</div>
    </div>`;
    return;
  }

  const statusColor = { pending: '#F5B800', paid: '#38A169', cancelled: '#E53E3E', refunded: '#7A8299' };
  const statusLabel = { pending: 'Ожидает оплаты', paid: 'Оплачен', cancelled: 'Отменён', refunded: 'Возврат' };

  el.innerHTML = orders.map(o => `
    <div style="background:var(--dark-3);border:1px solid var(--border);border-radius:20px;padding:24px;margin-bottom:16px">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:12px">
        <div>
          <span style="font-family:'Unbounded',sans-serif;font-size:14px">Заказ #${o.id?.slice(0,8) || '—'}</span>
          <span style="margin-left:12px;background:${statusColor[o.status] || '#888'}22;
                       color:${statusColor[o.status] || '#888'};padding:3px 10px;border-radius:20px;font-size:12px;font-weight:600">
            ${statusLabel[o.status] || o.status}
          </span>
        </div>
        <div style="font-family:'Unbounded',sans-serif;color:var(--gold-lt)">${fmt(o.total_amount)} ₸</div>
      </div>
      <div style="color:var(--muted);font-size:13px">${formatDate(o.created_at)}</div>
      ${o.status === 'pending' ? `
        <button class="btn btn-outline" style="margin-top:12px;font-size:13px"
                onclick="cancelOrder('${o.id}')">Отменить заказ</button>` : ''}
    </div>`).join('');
}

async function cancelOrder(id) {
  if (!confirm('Отменить заказ?')) return;
  const res = await api.cancelOrder(id);
  if (res?.success) { showToast('Заказ отменён', 'info'); loadOrders(); }
  else showToast(res?.error || 'Ошибка', 'error');
}


async function loadHistory() {
  if (!authState.isLoggedIn()) { showPage('login'); return; }
  const el = document.getElementById('history-list');
  el.innerHTML = '<div class="spinner"></div>';

  let payments = [];
  try {
    const data = await api.getPaymentHistory();
    if (data && data.payments) payments = data.payments;
  } catch {}

  if (payments.length === 0) {
    el.innerHTML = `<div style="text-align:center;padding:60px;color:var(--muted)">
      <div style="font-size:48px;margin-bottom:16px">💳</div>
      <div style="font-size:18px;font-weight:600">История платежей пуста</div>
    </div>`;
    return;
  }

  const statusColor = { success: '#38A169', failed: '#E53E3E', pending: '#F5B800', refunded: '#7A8299' };
  const methodLabel = { card: '💳 Карта', kaspi_pay: '📱 Kaspi', halyk_bank: '🏦 Halyk' };

  el.innerHTML = payments.map(p => `
    <div style="background:var(--dark-3);border:1px solid var(--border);border-radius:16px;padding:20px;margin-bottom:12px;
                display:flex;justify-content:space-between;align-items:center">
      <div>
        <div style="font-weight:600;margin-bottom:4px">${methodLabel[p.method] || p.method}</div>
        <div style="color:var(--muted);font-size:13px">${p.transaction_no || '—'}</div>
        <div style="color:var(--muted);font-size:12px;margin-top:2px">${formatDate(p.created_at)}</div>
      </div>
      <div style="text-align:right">
        <div style="font-family:'Unbounded',sans-serif;font-size:18px;color:var(--gold-lt)">${fmt(p.amount)} ₸</div>
        <div style="background:${statusColor[p.status] || '#888'}22;color:${statusColor[p.status] || '#888'};
                    padding:3px 10px;border-radius:20px;font-size:12px;font-weight:600;margin-top:4px;display:inline-block">
          ${p.status === 'success' ? 'Успешно' : p.status === 'failed' ? 'Отклонён' : p.status}
        </div>
        ${p.status === 'failed' ? `<div style="color:var(--red);font-size:11px;margin-top:4px">
          ⚠️ Платёж #${p.global_count} — каждый 5-й отклоняется</div>` : ''}
      </div>
    </div>`).join('');
}




function R(from, fromName, to, toName, dep, dur, price, trainNum, trainName, type, amenities, stops) {
  const [dh, dm] = dep.split(':').map(Number);
  const totalArr = dh * 60 + dm + dur;
  const ah = String(Math.floor((totalArr % 1440) / 60)).padStart(2,'0');
  const am = String(totalArr % 60).padStart(2,'0');
  return {
    dep, arr:`${ah}:${am}`, dur, price,
    from: fromName, to: toName,
    train:{ number: trainNum, name: trainName, type, amenities },
    stops: (stops||[]).map(s => ({station:{city:s}}))
  };
}


const ROUTE_PAIRS = {

  'ast-alm': R('ast','Астана',    'alm','Алматы',    '08:00', 720, 8500, '001Ж','Тальго Астана',  'talgo',['wifi','conditioner','bio_toilet','restaurant','charging'],['Қарағанды','Балқаш']),
  'ast-shm': R('ast','Астана',    'shm','Шымкент',   '18:00',1080, 6200, '017П','Казахстан',      'coupe',['conditioner','bio_toilet'],[]),
  'ast-akt': R('ast','Астана',    'akt','Актобе',    '22:00', 600, 5500, '051Ж','Экспресс КЖД',  'lux',  ['conditioner','bio_toilet','charging'],[]),
  'ast-smk': R('ast','Астана',    'smk','Семей',     '20:00', 780, 5000, '003П','Байтерек',       'coupe',['conditioner','bio_toilet'],['Павлодар']),
  'ast-krd': R('ast','Астана',    'krd','Қарағанды', '07:00', 270, 2800, '019Ж','Сарыарқа',      'talgo',['wifi','conditioner','charging'],[]),
  'ast-pav': R('ast','Астана',    'pav','Павлодар',  '09:30', 300, 3100, '057П','Ертіс',          'coupe',['conditioner','bio_toilet'],[]),
  'ast-kst': R('ast','Астана',    'kst','Қостанай',  '21:00', 600, 4500, '079П','Тобол',          'coupe',['conditioner'],[]),
  'ast-pet': R('ast','Астана',    'pet','Петропавл', '08:00', 360, 3800, '093П','Ишім',           'coupe',['conditioner','bio_toilet'],[]),
  'ast-uko': R('ast','Астана',    'uko','Өскемен',   '19:00', 840, 5200, '023П','Алтай',          'coupe',['conditioner','bio_toilet'],['Павлодар']),
  'ast-atb': R('ast','Астана',    'atb','Атырау',    '17:00',1200, 7800, '065П','Жайық',          'coupe',['conditioner','bio_toilet'],[]),
  'ast-kzl': R('ast','Астана',    'kzl','Қызылорда', '16:00', 840, 5900, '031П','Арал',           'coupe',['conditioner'],[]),
  'ast-trt': R('ast','Астана',    'trt','Тараз',     '15:00',1080, 6800, '045П','Жамбыл',         'coupe',['conditioner','bio_toilet'],[]),
  'ast-krd2':R('ast','Астана',    'krd','Қарағанды', '13:00', 270, 2900, '021Ж','Сарыарқа-2',    'talgo',['wifi','conditioner','charging'],[]),
  'ast-tld': R('ast','Астана',    'tld','Талдықорған','12:00', 900, 6200, '069П','Іле',            'coupe',['conditioner','bio_toilet'],[]),
  'ast-zhb': R('ast','Астана',    'zhb','Жезқазған',  '21:30', 600, 4800, '085П','Сарыарқа',      'coupe',['conditioner'],[]),
  'ast-blt': R('ast','Астана',    'blt','Балқаш',    '06:00', 480, 3900, '087П','Балқаш',         'coupe',['conditioner'],[]),
  'ast-zhn': R('ast','Астана',    'zhn','Жаңаөзен',  '15:00',1500,10200, '099П','Маңғыстау',      'coupe',['conditioner','bio_toilet'],[]),


  'alm-ast': R('alm','Алматы',    'ast','Астана',    '09:00', 720, 8500, '004Ж','Тальго Алматы',  'talgo',['wifi','conditioner','bio_toilet','charging'],['Балқаш','Қарағанды']),
  'alm-shm': R('alm','Алматы',    'shm','Шымкент',   '07:30', 360, 3200, '013Ж','Жібек Жолы',    'talgo',['wifi','conditioner','charging'],[]),
  'alm-smk': R('alm','Алматы',    'smk','Семей',     '18:00', 900, 6500, '025П','Алтай',          'coupe',['conditioner','bio_toilet'],[]),
  'alm-trt': R('alm','Алматы',    'trt','Тараз',     '06:00', 300, 2900, '041П','Жамбыл',         'coupe',['conditioner'],[]),
  'alm-krd': R('alm','Алматы',    'krd','Қарағанды', '20:00', 720, 5800, '027П','Сарыарқа',       'coupe',['conditioner','bio_toilet'],[]),
  'alm-uko': R('alm','Алматы',    'uko','Өскемен',   '17:00',1200, 8200, '049П','Алтай',          'coupe',['conditioner','bio_toilet'],[]),
  'alm-tld': R('alm','Алматы',    'tld','Талдықорған','08:00', 270, 2400, '055П','Іле',            'coupe',['conditioner'],[]),
  'alm-akt': R('alm','Алматы',    'akt','Актобе',    '14:00',1440, 9800, '075П','Батыс',           'coupe',['conditioner','bio_toilet'],[]),
  'alm-kzl': R('alm','Алматы',    'kzl','Қызылорда', '22:00', 540, 4800, '033П','Арал',            'coupe',['conditioner'],[]),
  'alm-atb': R('alm','Алматы',    'atb','Атырау',    '08:00',1440,10500, '095П','Жайық',           'coupe',['conditioner','bio_toilet'],[]),
  'alm-kst': R('alm','Алматы',    'kst','Қостанай',  '16:00',1440, 9200, '097П','Тобол',           'coupe',['conditioner'],[]),
  'alm-pav': R('alm','Алматы',    'pav','Павлодар',  '19:00', 960, 7100, '059П','Ертіс',           'coupe',['conditioner','bio_toilet'],[]),
  'alm-pet': R('alm','Алматы',    'pet','Петропавл', '20:00',1080, 7800, '061П','Ишім',            'coupe',['conditioner'],[]),
  'alm-zhb': R('alm','Алматы',    'zhb','Жезқазған',  '11:00', 960, 6500, '083П','Балқаш',         'coupe',['conditioner'],[]),
  'alm-blt': R('alm','Алматы',    'blt','Балқаш',    '10:00', 480, 4100, '091П','Балқаш',          'coupe',['conditioner'],[]),

  // ── Шымкент ──────────────────────────────────────────
  'shm-ast': R('shm','Шымкент',   'ast','Астана',    '17:00',1080, 6200, '083П','Жетысу',          'coupe',['conditioner'],[]),
  'shm-alm': R('shm','Шымкент',   'alm','Алматы',    '14:00', 360, 3200, '014Ж','Жібек Жолы',    'talgo',['wifi','conditioner','charging'],[]),
  'shm-trt': R('shm','Шымкент',   'trt','Тараз',     '09:00', 150, 1500, '071П','Арыс',           'coupe',['conditioner'],[]),
  'shm-kzl': R('shm','Шымкент',   'kzl','Қызылорда', '22:00', 540, 4100, '035П','Арал',           'coupe',['conditioner','bio_toilet'],[]),
  'shm-akt': R('shm','Шымкент',   'akt','Актобе',    '08:00',1200, 8500, '077П','Батыс',           'coupe',['conditioner'],[]),
  'shm-krd': R('shm','Шымкент',   'krd','Қарағанды', '09:00', 960, 6400, '079П','Сарыарқа',       'coupe',['conditioner','bio_toilet'],[]),
  'shm-atb': R('shm','Шымкент',   'atb','Атырау',    '19:00',1080, 7200, '081П','Жайық',           'coupe',['conditioner'],[]),
  'shm-pav': R('shm','Шымкент',   'pav','Павлодар',  '15:00',1320, 8800, '085П','Ертіс',           'coupe',['conditioner'],[]),
  'shm-smk': R('shm','Шымкент',   'smk','Семей',     '16:00',1440, 9000, '087П','Байтерек',        'coupe',['conditioner','bio_toilet'],[]),
  'shm-tld': R('shm','Шымкент',   'tld','Талдықорған','07:00', 540, 4200, '089П','Іле',             'coupe',['conditioner'],[]),

  // ── Актобе ──────────────────────────────────────────
  'akt-ast': R('akt','Актобе',    'ast','Астана',    '10:00', 600, 5500, '052Ж','Экспресс КЖД',   'lux',  ['conditioner','bio_toilet','charging'],[]),
  'akt-alm': R('akt','Актобе',    'alm','Алматы',    '08:00',1440, 9800, '076П','Батыс',           'coupe',['conditioner','bio_toilet'],[]),
  'akt-atb': R('akt','Актобе',    'atb','Атырау',    '08:00', 360, 3900, '067П','Жайық',           'coupe',['conditioner','bio_toilet'],[]),
  'akt-kst': R('akt','Актобе',    'kst','Қостанай',  '20:00', 540, 4200, '081П','Тобол',           'coupe',['conditioner'],[]),
  'akt-shm': R('akt','Актобе',    'shm','Шымкент',   '12:00',1200, 8500, '078П','Батыс',           'coupe',['conditioner'],[]),
  'akt-krd': R('akt','Актобе',    'krd','Қарағанды', '16:00', 840, 5900, '082П','Сарыарқа',       'coupe',['conditioner'],[]),
  'akt-pet': R('akt','Актобе',    'pet','Петропавл', '14:00', 780, 5600, '084П','Ишім',            'coupe',['conditioner'],[]),
  'akt-uko': R('akt','Актобе',    'uko','Өскемен',   '09:00',1320, 8900, '086П','Алтай',           'coupe',['conditioner'],[]),
  'akt-zhn': R('akt','Актобе',    'zhn','Жаңаөзен',  '22:00', 720, 5800, '090П','Маңғыстау',      'coupe',['conditioner','bio_toilet'],[]),
  'akt-akt2':R('akt','Актобе',    'akt2','Ақтау',    '08:00', 960, 6900, '092П','Каспий',          'coupe',['conditioner','bio_toilet'],[]),

  // ── Семей ──────────────────────────────────────────
  'smk-ast': R('smk','Семей',     'ast','Астана',    '21:00', 780, 5000, '004П','Байтерек',        'coupe',['conditioner','bio_toilet'],['Павлодар']),
  'smk-alm': R('smk','Семей',     'alm','Алматы',    '19:00', 900, 6500, '026П','Алтай',           'coupe',['conditioner','bio_toilet'],[]),
  'smk-uko': R('smk','Семей',     'uko','Өскемен',   '10:00', 360, 3300, '061П','Иртыш',           'coupe',['conditioner'],[]),
  'smk-pav': R('smk','Семей',     'pav','Павлодар',  '08:00', 300, 2700, '073П','Ертіс',           'coupe',['conditioner'],[]),
  'smk-krd': R('smk','Семей',     'krd','Қарағанды', '15:00', 600, 4200, '075П','Сарыарқа',       'coupe',['conditioner'],[]),
  'smk-ast2':R('smk','Семей',     'ast','Астана',    '06:00', 780, 5200, '006П','Байтерек-2',      'coupe',['conditioner','bio_toilet'],['Павлодар']),
  'smk-shm': R('smk','Семей',     'shm','Шымкент',   '18:00',1440, 9000, '088П','Байтерек',        'coupe',['conditioner','bio_toilet'],[]),
  'smk-trt': R('smk','Семей',     'trt','Тараз',     '09:00',1440, 9500, '096П','Жамбыл',          'coupe',['conditioner'],[]),

  // ── Павлодар ──────────────────────────────────────────
  'pav-ast': R('pav','Павлодар',  'ast','Астана',    '16:00', 300, 3100, '058П','Ертіс',           'coupe',['conditioner','bio_toilet'],[]),
  'pav-uko': R('pav','Павлодар',  'uko','Өскемен',   '09:00', 360, 3500, '063П','Иртыш',           'coupe',['conditioner'],[]),
  'pav-smk': R('pav','Павлодар',  'smk','Семей',     '15:00', 300, 2700, '074П','Ертіс',           'coupe',['conditioner'],[]),
  'pav-krd': R('pav','Павлодар',  'krd','Қарағанды', '07:00', 360, 3200, '077П','Сарыарқа',       'coupe',['conditioner'],[]),
  'pav-alm': R('pav','Павлодар',  'alm','Алматы',    '08:00', 960, 7100, '060П','Ертіс',           'coupe',['conditioner','bio_toilet'],[]),
  'pav-pet': R('pav','Павлодар',  'pet','Петропавл', '10:00', 480, 3800, '070П','Ишім',            'coupe',['conditioner'],[]),
  'pav-shm': R('pav','Павлодар',  'shm','Шымкент',   '14:00',1320, 8800, '086П','Жамбыл',          'coupe',['conditioner'],[]),
  'pav-kst': R('pav','Павлодар',  'kst','Қостанай',  '18:00', 720, 4900, '094П','Тобол',           'coupe',['conditioner'],[]),

  // ── Қарағанды ──────────────────────────────────────────
  'krd-ast': R('krd','Қарағанды', 'ast','Астана',    '13:00', 270, 2800, '020Ж','Сарыарқа',       'talgo',['wifi','conditioner','charging'],[]),
  'krd-alm': R('krd','Қарағанды', 'alm','Алматы',    '21:00', 720, 5800, '028П','Сарыарқа',       'coupe',['conditioner','bio_toilet'],[]),
  'krd-pav': R('krd','Қарағанды', 'pav','Павлодар',  '10:00', 360, 3200, '078П','Сарыарқа',       'coupe',['conditioner'],[]),
  'krd-smk': R('krd','Қарағанды', 'smk','Семей',     '08:00', 600, 4200, '076П','Алтай',           'coupe',['conditioner'],[]),
  'krd-shm': R('krd','Қарағанды', 'shm','Шымкент',   '09:00', 960, 6400, '080П','Жамбыл',          'coupe',['conditioner','bio_toilet'],[]),
  'krd-akt': R('krd','Қарағанды', 'akt','Актобе',    '17:00', 840, 5900, '082П','Батыс',           'coupe',['conditioner'],[]),
  'krd-uko': R('krd','Қарағанды', 'uko','Өскемен',   '20:00', 780, 5600, '084П','Алтай',           'coupe',['conditioner'],[]),
  'krd-kzl': R('krd','Қарағанды', 'kzl','Қызылорда', '07:00', 720, 5100, '086П','Арал',            'coupe',['conditioner'],[]),
  'krd-trt': R('krd','Қарағанды', 'trt','Тараз',     '08:00', 840, 5800, '088П','Жамбыл',          'coupe',['conditioner'],[]),
  'krd-zhb': R('krd','Қарағанды', 'zhb','Жезқазған',  '06:00', 360, 2800, '090П','Балқаш',         'coupe',['conditioner'],[]),
  'krd-blt': R('krd','Қарағанды', 'blt','Балқаш',    '08:00', 240, 2100, '092П','Балқаш',          'coupe',['conditioner'],[]),
  'krd-pet': R('krd','Қарағанды', 'pet','Петропавл', '10:00', 600, 4400, '094П','Ишім',            'coupe',['conditioner'],[]),
  'krd-kst': R('krd','Қарағанды', 'kst','Қостанай',  '16:00', 720, 5200, '096П','Тобол',           'coupe',['conditioner'],[]),
  'krd-atb': R('krd','Қарағанды', 'atb','Атырау',    '14:00',1200, 8200, '098П','Жайық',           'coupe',['conditioner'],[]),

  // ── Қостанай ──────────────────────────────────────────
  'kst-ast': R('kst','Қостанай',  'ast','Астана',    '09:00', 600, 4500, '080П','Тобол',           'coupe',['conditioner'],[]),
  'kst-akt': R('kst','Қостанай',  'akt','Актобе',    '22:00', 540, 4200, '082П','Тобол',           'coupe',['conditioner'],[]),
  'kst-pet': R('kst','Қостанай',  'pet','Петропавл', '09:00', 300, 2600, '091П','Ишім',            'coupe',['conditioner'],[]),
  'kst-alm': R('kst','Қостанай',  'alm','Алматы',    '14:00',1440, 9200, '098П','Тобол',           'coupe',['conditioner'],[]),
  'kst-krd': R('kst','Қостанай',  'krd','Қарағанды', '11:00', 720, 5200, '097П','Сарыарқа',       'coupe',['conditioner'],[]),
  'kst-pav': R('kst','Қостанай',  'pav','Павлодар',  '07:00', 720, 4900, '095П','Ертіс',           'coupe',['conditioner'],[]),
  'kst-atb': R('kst','Қостанай',  'atb','Атырау',    '20:00',1080, 7600, '093П','Жайық',           'coupe',['conditioner'],[]),

  // ── Петропавл ──────────────────────────────────────────
  'pet-ast': R('pet','Петропавл', 'ast','Астана',    '16:00', 360, 3800, '094П','Ишім',            'coupe',['conditioner','bio_toilet'],[]),
  'pet-kst': R('pet','Петропавл', 'kst','Қостанай',  '11:00', 300, 2600, '092П','Ишім',            'coupe',['conditioner'],[]),
  'pet-pav': R('pet','Петропавл', 'pav','Павлодар',  '08:00', 480, 3800, '071П','Ертіс',           'coupe',['conditioner'],[]),
  'pet-akt': R('pet','Петропавл', 'akt','Актобе',    '18:00', 780, 5600, '085П','Батыс',           'coupe',['conditioner'],[]),
  'pet-krd': R('pet','Петропавл', 'krd','Қарағанды', '14:00', 600, 4400, '095П','Сарыарқа',       'coupe',['conditioner'],[]),
  'pet-alm': R('pet','Петропавл', 'alm','Алматы',    '09:00',1080, 7800, '062П','Ертіс',           'coupe',['conditioner'],[]),

  // ── Атырау ──────────────────────────────────────────
  'atb-akt': R('atb','Атырау',    'akt','Актобе',    '16:00', 360, 3900, '068П','Жайық',           'coupe',['conditioner','bio_toilet'],[]),
  'atb-ast': R('atb','Атырау',    'ast','Астана',    '15:00',1200, 7800, '066П','Жайық',           'coupe',['conditioner','bio_toilet'],[]),
  'atb-akt2':R('atb','Атырау',    'akt2','Ақтау',    '10:00', 600, 5200, '069П','Каспий',          'coupe',['conditioner','bio_toilet'],[]),
  'atb-kst': R('atb','Атырау',    'kst','Қостанай',  '08:00',1080, 7600, '094П','Тобол',           'coupe',['conditioner'],[]),
  'atb-krd': R('atb','Атырау',    'krd','Қарағанды', '09:00',1200, 8200, '099П','Сарыарқа',       'coupe',['conditioner'],[]),
  'atb-alm': R('atb','Атырау',    'alm','Алматы',    '06:00',1440,10500, '096П','Жайық',           'coupe',['conditioner','bio_toilet'],[]),
  'atb-zhn': R('atb','Атырау',    'zhn','Жаңаөзен',  '08:00', 720, 5600, '101П','Маңғыстау',      'coupe',['conditioner','bio_toilet'],[]),

  // ── Өскемен ──────────────────────────────────────────
  'uko-ast': R('uko','Өскемен',   'ast','Астана',    '11:00', 840, 5200, '024П','Алтай',           'coupe',['conditioner','bio_toilet'],['Павлодар']),
  'uko-smk': R('uko','Өскемен',   'smk','Семей',     '18:00', 360, 3300, '062П','Иртыш',           'coupe',['conditioner'],[]),
  'uko-pav': R('uko','Өскемен',   'pav','Павлодар',  '08:00', 360, 3500, '064П','Иртыш',           'coupe',['conditioner'],[]),
  'uko-alm': R('uko','Өскемен',   'alm','Алматы',    '15:00', 960, 7200, '050П','Алтай',           'coupe',['conditioner','bio_toilet'],[]),
  'uko-krd': R('uko','Өскемен',   'krd','Қарағанды', '09:00', 780, 5600, '085П','Сарыарқа',       'coupe',['conditioner'],[]),
  'uko-akt': R('uko','Өскемен',   'akt','Актобе',    '16:00',1320, 8900, '087П','Батыс',           'coupe',['conditioner'],[]),
  'uko-shm': R('uko','Өскемен',   'shm','Шымкент',   '10:00',1440,10200, '089П','Жамбыл',          'coupe',['conditioner'],[]),
  'uko-trt': R('uko','Өскемен',   'trt','Тараз',     '11:00',1440,10500, '091П','Жамбыл',          'coupe',['conditioner'],[]),

  // ── Қызылорда ──────────────────────────────────────────
  'kzl-ast': R('kzl','Қызылорда', 'ast','Астана',    '08:00', 840, 5900, '032П','Арал',            'coupe',['conditioner'],[]),
  'kzl-shm': R('kzl','Қызылорда', 'shm','Шымкент',   '09:00', 540, 4100, '036П','Арал',            'coupe',['conditioner','bio_toilet'],[]),
  'kzl-alm': R('kzl','Қызылорда', 'alm','Алматы',    '10:00', 540, 4800, '034П','Арал',            'coupe',['conditioner'],[]),
  'kzl-trt': R('kzl','Қызылорда', 'trt','Тараз',     '14:00', 360, 3100, '038П','Сырдария',        'coupe',['conditioner','bio_toilet'],[]),
  'kzl-akt': R('kzl','Қызылорда', 'akt','Актобе',    '08:00', 960, 6800, '040П','Батыс',           'coupe',['conditioner'],[]),
  'kzl-krd': R('kzl','Қызылорда', 'krd','Қарағанды', '16:00', 720, 5100, '087П','Сарыарқа',       'coupe',['conditioner'],[]),
  'kzl-atb': R('kzl','Қызылорда', 'atb','Атырау',    '07:00', 960, 6900, '039П','Жайық',           'coupe',['conditioner'],[]),
  'kzl-akt2':R('kzl','Қызылорда', 'akt2','Ақтау',    '09:00', 840, 5900, '041П','Каспий',          'coupe',['conditioner'],[]),
  'kzl-zhn': R('kzl','Қызылорда', 'zhn','Жаңаөзен',  '06:00',1080, 7500, '043П','Маңғыстау',      'coupe',['conditioner'],[]),

  // ── Тараз ──────────────────────────────────────────
  'trt-alm': R('trt','Тараз',     'alm','Алматы',    '13:00', 300, 2900, '042П','Жамбыл',          'coupe',['conditioner'],[]),
  'trt-shm': R('trt','Тараз',     'shm','Шымкент',   '12:00', 150, 1500, '072П','Арыс',            'coupe',['conditioner'],[]),
  'trt-ast': R('trt','Тараз',     'ast','Астана',     '21:00',1080, 6800, '046П','Жамбыл',          'coupe',['conditioner','bio_toilet'],[]),
  'trt-kzl': R('trt','Тараз',     'kzl','Қызылорда', '08:00', 360, 3100, '037П','Сырдария',        'coupe',['conditioner','bio_toilet'],[]),
  'trt-akt': R('trt','Тараз',     'akt','Актобе',    '20:00',1080, 7200, '089П','Батыс',            'coupe',['conditioner'],[]),
  'trt-krd': R('trt','Тараз',     'krd','Қарағанды', '07:00', 840, 5800, '044П','Сарыарқа',       'coupe',['conditioner'],[]),
  'trt-atb': R('trt','Тараз',     'atb','Атырау',    '15:00',1080, 7500, '048П','Жайық',           'coupe',['conditioner'],[]),
  'trt-pav': R('trt','Тараз',     'pav','Павлодар',  '08:00',1440, 9800, '050П','Ертіс',           'coupe',['conditioner'],[]),
  'trt-smk': R('trt','Тараз',     'smk','Семей',     '09:00',1440, 9500, '052П','Алтай',           'coupe',['conditioner'],[]),
  'trt-pet': R('trt','Тараз',     'pet','Петропавл', '10:00',1440,10200, '054П','Ишім',            'coupe',['conditioner'],[]),
  'trt-uko': R('trt','Тараз',     'uko','Өскемен',   '11:00',1440,10500, '056П','Алтай',           'coupe',['conditioner'],[]),

  // ── Талдықорған ──────────────────────────────────────────
  'tld-alm': R('tld','Талдықорған','alm','Алматы',   '14:00', 270, 2400, '056П','Іле',             'coupe',['conditioner'],[]),
  'tld-ast': R('tld','Талдықорған','ast','Астана',    '09:00', 900, 6200, '070П','Іле',             'coupe',['conditioner','bio_toilet'],[]),
  'tld-shm': R('tld','Талдықорған','shm','Шымкент',   '08:00', 540, 4200, '090П','Іле',             'coupe',['conditioner'],[]),
  'tld-kzl': R('tld','Талдықорған','kzl','Қызылорда', '15:00', 720, 5400, '092П','Арал',            'coupe',['conditioner'],[]),
  'tld-krd': R('tld','Талдықорған','krd','Қарағанды', '10:00', 720, 5300, '094П','Сарыарқа',       'coupe',['conditioner'],[]),
  'tld-smk': R('tld','Талдықорған','smk','Семей',     '07:00', 960, 6800, '096П','Алтай',           'coupe',['conditioner'],[]),
  'tld-uko': R('tld','Талдықорған','uko','Өскемен',   '12:00',1200, 8100, '098П','Иртыш',           'coupe',['conditioner'],[]),

  // ── Ақтау ──────────────────────────────────────────
  'akt2-atb':R('akt2','Ақтау',    'atb','Атырау',    '10:00', 600, 5200, '070П','Каспий',          'coupe',['conditioner','bio_toilet'],[]),
  'akt2-akt':R('akt2','Ақтау',    'akt','Актобе',    '08:00', 960, 6900, '093П','Каспий',          'coupe',['conditioner','bio_toilet'],[]),
  'akt2-kzl':R('akt2','Ақтау',    'kzl','Қызылорда', '09:00', 840, 5900, '042П','Каспий',          'coupe',['conditioner'],[]),
  'akt2-ast':R('akt2','Ақтау',    'ast','Астана',    '12:00',1680,11500, '044П','Маңғыстау',       'coupe',['conditioner','bio_toilet'],[]),
  'akt2-alm':R('akt2','Ақтау',    'alm','Алматы',    '14:00',1440,10800, '046П','Каспий',          'coupe',['conditioner','bio_toilet'],[]),
  'akt2-shm':R('akt2','Ақтау',    'shm','Шымкент',   '10:00',1200, 8800, '048П','Маңғыстау',       'coupe',['conditioner'],[]),
  'akt2-zhn':R('akt2','Ақтау',    'zhn','Жаңаөзен',  '08:00', 180, 1800, '050П','Маңғыстау',       'coupe',['conditioner'],[]),

  // ── Жаңаөзен ──────────────────────────────────────────
  'zhn-akt2':R('zhn','Жаңаөзен',  'akt2','Ақтау',   '10:00', 180, 1800, '051П','Маңғыстау',       'coupe',['conditioner'],[]),
  'zhn-atb': R('zhn','Жаңаөзен',  'atb','Атырау',    '08:00', 720, 5600, '102П','Маңғыстау',       'coupe',['conditioner','bio_toilet'],[]),
  'zhn-kzl': R('zhn','Жаңаөзен',  'kzl','Қызылорда', '09:00',1080, 7500, '044П','Арал',            'coupe',['conditioner'],[]),
  'zhn-akt': R('zhn','Жаңаөзен',  'akt','Актобе',    '20:00', 720, 5800, '091П','Батыс',           'coupe',['conditioner'],[]),
  'zhn-ast': R('zhn','Жаңаөзен',  'ast','Астана',    '10:00',1500,10200, '100П','Маңғыстау',       'coupe',['conditioner','bio_toilet'],[]),
  'zhn-alm': R('zhn','Жаңаөзен',  'alm','Алматы',    '08:00',1440,10500, '102П','Маңғыстау',       'coupe',['conditioner','bio_toilet'],[]),
  'zhn-shm': R('zhn','Жаңаөзен',  'shm','Шымкент',   '12:00',1080, 7800, '104П','Маңғыстау',       'coupe',['conditioner'],[]),

  // ── Жезқазған ──────────────────────────────────────────
  'zhb-ast': R('zhb','Жезқазған', 'ast','Астана',    '09:00', 600, 4800, '086П','Сарыарқа',       'coupe',['conditioner'],[]),
  'zhb-alm': R('zhb','Жезқазған', 'alm','Алматы',    '10:00', 960, 6500, '084П','Балқаш',          'coupe',['conditioner'],[]),
  'zhb-krd': R('zhb','Жезқазған', 'krd','Қарағанды', '08:00', 360, 2800, '091П','Сарыарқа',       'coupe',['conditioner'],[]),
  'zhb-kzl': R('zhb','Жезқазған', 'kzl','Қызылорда', '15:00', 600, 4400, '093П','Арал',            'coupe',['conditioner'],[]),
  'zhb-shm': R('zhb','Жезқазған', 'shm','Шымкент',   '08:00', 960, 6800, '095П','Жамбыл',          'coupe',['conditioner'],[]),
  'zhb-akt': R('zhb','Жезқазған', 'akt','Актобе',    '12:00', 720, 5200, '097П','Батыс',           'coupe',['conditioner'],[]),
  'zhb-blt': R('zhb','Жезқазған', 'blt','Балқаш',    '09:00', 240, 2200, '099П','Балқаш',          'coupe',['conditioner'],[]),
  'zhb-trt': R('zhb','Жезқазған', 'trt','Тараз',     '07:00', 840, 6000, '101П','Жамбыл',          'coupe',['conditioner'],[]),

  // ── Балқаш ──────────────────────────────────────────
  'blt-ast': R('blt','Балқаш',    'ast','Астана',    '08:00', 480, 3900, '088П','Балқаш',          'coupe',['conditioner'],[]),
  'blt-alm': R('blt','Балқаш',    'alm','Алматы',    '10:00', 480, 4100, '092П','Балқаш',          'coupe',['conditioner'],[]),
  'blt-krd': R('blt','Балқаш',    'krd','Қарағанды', '12:00', 240, 2100, '093П','Сарыарқа',       'coupe',['conditioner'],[]),
  'blt-zhb': R('blt','Балқаш',    'zhb','Жезқазған',  '14:00', 240, 2200, '100П','Балқаш',         'coupe',['conditioner'],[]),
  'blt-shm': R('blt','Балқаш',    'shm','Шымкент',   '09:00', 720, 5500, '094П','Жамбыл',          'coupe',['conditioner'],[]),
  'blt-trt': R('blt','Балқаш',    'trt','Тараз',     '07:00', 720, 5300, '096П','Жамбыл',          'coupe',['conditioner'],[]),
};

// Список популярных маршрутов (показываются как быстрые ссылки)
const POPULAR_ROUTES = [
  { from:'ast', to:'alm', label:'Астана → Алматы' },
  { from:'alm', to:'ast', label:'Алматы → Астана' },
  { from:'ast', to:'shm', label:'Астана → Шымкент' },
  { from:'ast', to:'akt', label:'Астана → Актобе' },
  { from:'ast', to:'krd', label:'Астана → Қарағанды' },
  { from:'ast', to:'smk', label:'Астана → Семей' },
  { from:'ast', to:'pav', label:'Астана → Павлодар' },
  { from:'alm', to:'shm', label:'Алматы → Шымкент' },
  { from:'alm', to:'smk', label:'Алматы → Семей' },
  { from:'alm', to:'trt', label:'Алматы → Тараз' },
  { from:'shm', to:'alm', label:'Шымкент → Алматы' },
  { from:'krd', to:'ast', label:'Қарағанды → Астана' },
  { from:'pav', to:'ast', label:'Павлодар → Астана' },
  { from:'smk', to:'alm', label:'Семей → Алматы' },
  { from:'trt', to:'alm', label:'Тараз → Алматы' },
  { from:'trt', to:'shm', label:'Тараз → Шымкент' },
  { from:'trt', to:'kzl', label:'Тараз → Қызылорда' },
  { from:'kzl', to:'shm', label:'Қызылорда → Шымкент' },
  { from:'kzl', to:'ast', label:'Қызылорда → Астана' },
];

// Динамически обновить список популярных маршрутов под выбранный город
function updatePopularRoutes() {
  const from = document.getElementById('from-station').value;
  const container = document.getElementById('popular-routes');
  if (!container) return;

  let filtered;

  if (from) {
    // Сначала ищем в POPULAR_ROUTES
    filtered = POPULAR_ROUTES.filter(r => r.from === from).slice(0, 6);

    // Если не нашли — берём все маршруты из города из ROUTE_PAIRS
    if (filtered.length === 0) {
      filtered = Object.entries(ROUTE_PAIRS)
          .filter(([key]) => key.startsWith(from + '-'))
          .slice(0, 6)
          .map(([key, r]) => {
            const to = key.split('-').slice(1).join('-');
            return { from, to, label: `${r.from} → ${r.to}` };
          });
    }
  } else {
    // Без выбора города — общий список топ-6
    filtered = POPULAR_ROUTES.slice(0, 6);
  }

  container.innerHTML = filtered.map(r =>
      `<a href="#" onclick="quickSearch('${r.from}','${r.to}');return false"
        style="color:var(--blue-lt);font-size:13px;text-decoration:none;white-space:nowrap">
       ${r.label}
     </a>`
  ).join('');
}

// Добавляет часы к строке времени "HH:MM", возвращает {time, dayOffset}
function addHours(timeStr, hours) {
  const [h, m] = timeStr.split(':').map(Number);
  const total = h * 60 + m + hours * 60;
  const dayOffset = Math.floor(total / (24 * 60));
  const hh = String(Math.floor((total % (24 * 60)) / 60)).padStart(2, '0');
  const mm = String(total % 60).padStart(2, '0');
  return { time: `${hh}:${mm}`, dayOffset };
}

function getDemoRoutes(from, to, date) {
  const key = `${from}-${to}`;
  const tmpl = ROUTE_PAIRS[key];
  if (!tmpl) return [];

  const d = date || new Date().toISOString().split('T')[0];

  // 3 поезда: основной + сдвиги +5ч и +10ч с разными номерами/ценами
  const variants = [
    { shift: 0,  numSuffix: '',   priceMult: 1.00, seats: 36, typeOverride: null },
    { shift: 5,  numSuffix: 'А',  priceMult: 1.05, seats: 28, typeOverride: null },
    { shift: 10, numSuffix: 'Б',  priceMult: 0.95, seats: 18, typeOverride: null },
  ];

  return variants.map((v, i) => {
    const depResult = addHours(tmpl.dep, v.shift);
    const arrResult = addHours(tmpl.arr, v.shift);

    const depDate = new Date(d);
    depDate.setDate(depDate.getDate() + depResult.dayOffset);
    const arrDate = new Date(d);
    arrDate.setDate(arrDate.getDate() + arrResult.dayOffset + (arrResult.dayOffset < depResult.dayOffset ? 1 : 0));

    // Если прибытие раньше отправления по часам — добавляем день
    const depTotalMin = parseInt(depResult.time.split(':')[0]) * 60 + parseInt(depResult.time.split(':')[1]);
    const arrTotalMin = parseInt(arrResult.time.split(':')[0]) * 60 + parseInt(arrResult.time.split(':')[1]);
    const arrExtraDay = arrTotalMin <= depTotalMin ? 1 : 0;
    const finalArrDate = new Date(depDate);
    finalArrDate.setDate(finalArrDate.getDate() + arrExtraDay);

    const price = Math.round(tmpl.price * v.priceMult / 100) * 100;

    return {
      id: `demo-${key}-${i}`,
      train: {
        id: `t${i}`,
        ...tmpl.train,
        number: tmpl.train.number.replace(/\d+/, n => String(parseInt(n) + i * 2)) + v.numSuffix,
      },
      origin:      { id: from, city: tmpl.from, name: tmpl.from },
      destination: { id: to,   city: tmpl.to,   name: tmpl.to },
      departure_at: `${depDate.toISOString().split('T')[0]}T${depResult.time}:00Z`,
      arrival_at:   `${finalArrDate.toISOString().split('T')[0]}T${arrResult.time}:00Z`,
      duration_min: tmpl.dur,
      prices: { econom: price, coupe: Math.round(price * 1.8), lux: Math.round(price * 3.3) },
      available_seats: v.seats,
      stops: tmpl.stops || [],
    };
  });
}

function getDemoRoute(id) {
  const parts = id.split('-');
  const from = parts[1] || 'ast', to = parts[2] || 'alm';
  const routes = getDemoRoutes(from, to, null);
  return routes[0] || {
    id, train: { name:'Демо поезд', type:'coupe', amenities:[] },
    origin: { city: 'Астана' }, destination: { city: 'Алматы' },
    departure_at: new Date().toISOString(), arrival_at: new Date().toISOString(),
    duration_min: 720, prices: { econom: 8500, coupe: 15000, lux: 28000 },
  };
}

function getDemoCars(routeId) {
  return [1, 2, 3].map(carNum => {
    const cls = carNum === 3 ? 'lux' : 'coupe';
    const price = cls === 'lux' ? 28000 : 15000;
    const seats = [];

    for (let comp = 1; comp <= 9; comp++) {
      const category = comp === 1 ? 'disabled' : comp === 2 && carNum === 2 ? 'women' : 'standard';
      for (let s = 1; s <= 4; s++) {
        const seatNum = (comp - 1) * 4 + s;
        const occupied = [3, 7, 11, 12, 14, 15, 19, 20].includes(seatNum);
        seats.push({
          id: `demo-seat-${carNum}-${seatNum}`,
          car_id: `demo-car-${carNum}`,
          route_id: routeId,
          car_number: carNum,
          seat_number: seatNum,
          class: cls,
          category,
          is_occupied: occupied,
          price,
          position: s % 2 === 0 ? 'upper' : 'lower',
        });
      }
    }

    return {
      id: `demo-car-${carNum}`,
      route_id: routeId,
      number: carNum,
      class: cls,
      seats,
      amenities: carNum === 3 ? ['conditioner','bio_toilet','charging'] : ['conditioner','bio_toilet'],
    };
  });
}

// ─── HELPERS ───────────────────────────────────
function formatTime(dt) {
  if (!dt) return '--:--';
  try {
    return new Date(dt).toLocaleTimeString('ru-RU', { hour:'2-digit', minute:'2-digit' });
  } catch { return '--:--'; }
}

function formatDate(dt) {
  if (!dt) return '';
  try {
    return new Date(dt).toLocaleString('ru-RU', { day:'2-digit', month:'long', year:'numeric', hour:'2-digit', minute:'2-digit' });
  } catch { return dt; }
}

function formatDuration(min) {
  const h = Math.floor(min / 60), m = min % 60;
  return m > 0 ? `${h} ч ${m} мин` : `${h} ч`;
}

function fmt(n) {
  return Math.round(n || 0).toLocaleString('ru-RU');
}

function formatCard(el) {
  let v = el.value.replace(/\D/g, '').slice(0, 16);
  el.value = v.replace(/(.{4})/g, '$1 ').trim();
}

function formatExpiry(el) {
  let v = el.value.replace(/\D/g, '').slice(0, 4);
  if (v.length >= 2) v = v.slice(0,2) + '/' + v.slice(2);
  el.value = v;
}


let toastTimer;
function showToast(msg, type = 'success') {
  const t  = document.getElementById('toast');
  const ic = document.getElementById('toast-icon');
  const m  = document.getElementById('toast-msg');

  ic.textContent = type === 'success' ? '✅' : type === 'error' ? '❌' : 'ℹ️';
  m.textContent  = msg;
  t.className    = `toast ${type} show`;

  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove('show'), 4000);
}

function selectSeat(id) {
  const car = state.cars.find(c => c.seats && c.seats.some(s => s.id === id));
  if (!car) return;
  const seat = car.seats.find(s => s.id === id);
  if (seat) toggleSeat(seat);
}