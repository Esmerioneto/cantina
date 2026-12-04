import { add, dec, totals, reconcile, brl, norm, newRef, parseDiscount, cash } from './cart.js';

const $ = (id) => document.getElementById(id);
const PAY = [
  { id: 'DINHEIRO', label: 'Dinheiro', icon: '💵' },
  { id: 'PIX', label: 'PIX', icon: '◆' },
  { id: 'DEPOIS', label: 'Depois', icon: '🕒' },
];

const state = {
  categories: [],
  products: new Map(), // id -> produto
  cart: new Map(),     // id -> quantidade
  disc: { items: new Map(), order: null }, // descontos (ver parseDiscount)
  category: 0,         // 0 = Todos
  search: '',
  payment: null,       // nenhuma forma pré-selecionada
  ref: null,           // idempotência: mantido entre tentativas até o pedido mudar
  sending: false,
  cash: null,          // { received, change } do pagamento em dinheiro, só para mostrar o troco
  loaded: false,
};

// h cria elementos sem innerHTML (evita injeção a partir de dados cadastrados).
function h(tag, props = {}, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'class') el.className = v;
    else if (v !== false && v != null) el.setAttribute(k, v === true ? '' : v);
  }
  el.append(...kids.filter((k) => k != null));
  return el;
}

// ---------- catálogo ----------

async function loadCatalog() {
  try {
    const r = await fetch('/api/catalog', { cache: 'no-store' });
    if (r.status === 401) return location.assign('/login'); // sessão encerrada ou usuário desativado
    if (!r.ok) throw new Error();
    const data = await r.json();
    $('user-name').textContent = '👤 ' + data.user.name;
    $('admin-link').hidden = data.user.role !== 'ADMIN';
    state.categories = data.categories;
    state.products = new Map(data.products.map((p) => [p.id, p]));
    state.loaded = true;
    setStatus(true);
    const notes = reconcile(state.cart, state.products);
    if (notes.length) { toast(notes.join(' ')); cartChanged(); }
    if (state.category && !state.categories.some((c) => c.id === state.category)) state.category = 0;
    renderCategories();
    renderGrid();
    renderCart();
  } catch {
    setStatus(false);
    if (!state.loaded) renderGridError();
  }
}

function setStatus(ok) {
  const s = $('status');
  s.textContent = ok ? '● Conectado' : '⚠ Serviço local indisponível';
  s.classList.toggle('off', !ok);
}

function renderCategories() {
  const all = { id: 0, name: 'Todos', icon: '🍽️' };
  $('categories').replaceChildren(...[all, ...state.categories].map((c) =>
    h('li', {}, h('button', {
      class: 'cat' + (c.id === state.category ? ' active' : ''),
      'aria-pressed': String(c.id === state.category),
      onclick: () => { state.category = c.id; renderCategories(); renderGrid(); },
    }, h('span', { class: 'cat-icon', 'aria-hidden': 'true' }, c.icon || '•'), h('span', {}, c.name)))));
}

const cards = new Map(); // id -> elemento do card, para atualizar só o selo de quantidade

function renderGrid() {
  const q = norm(state.search);
  // busca geral: com texto digitado, pesquisa em todas as categorias
  const list = [...state.products.values()].filter((p) =>
    q ? norm(p.name).includes(q) : !state.category || p.category_id === state.category);
  cards.clear();
  if (!list.length) {
    const msg = state.products.size === 0 ? 'Nenhum produto cadastrado ainda. Cadastre no modo Admin.'
      : q ? `Nenhum produto encontrado para “${state.search}”.` : 'Nenhum produto nesta categoria.';
    $('grid').replaceChildren(h('div', { class: 'empty' }, h('span', { 'aria-hidden': 'true' }, '🔎'), h('p', {}, msg)));
    return;
  }
  $('grid').replaceChildren(...list.map(card));
  updateBadges();
}

function card(p) {
  const out = p.stock <= 0;
  const el = h('button', {
    class: 'card' + (out ? ' out' : ''),
    'aria-disabled': String(out),
    'aria-label': `${p.name}, ${brl(p.price_cents)}${out ? ', indisponível' : ''}`,
    title: p.description || p.name,
    onclick: () => addProduct(p.id, el),
  },
  photo(p, 'photo'),
  h('span', { class: 'name' }, p.name),
  h('span', { class: 'price' }, brl(p.price_cents)),
  out ? h('span', { class: 'flag' }, 'Esgotado') : h('span', { class: 'plus', 'aria-hidden': 'true' }, '+'),
  h('span', { class: 'qty-badge', hidden: true }));
  cards.set(p.id, el);
  return el;
}

function photo(p, cls) {
  const ph = () => h('span', { class: cls + ' ph', 'aria-hidden': 'true' },
    (state.categories.find((c) => c.id === p.category_id) || {}).icon || '🍽️');
  if (!p.image) return ph();
  const img = h('img', { class: cls, src: '/img/' + encodeURIComponent(p.image), alt: '', loading: 'lazy', decoding: 'async' });
  img.onerror = () => img.replaceWith(ph());
  return img;
}

function renderGridError() {
  $('grid').replaceChildren(h('div', { class: 'empty' },
    h('span', { 'aria-hidden': 'true' }, '⚠'),
    h('p', {}, 'Não foi possível carregar o catálogo. Verifique se o sistema da cantina está em execução.'),
    h('button', { class: 'btn', onclick: loadCatalog }, 'Tentar novamente')));
}

function updateBadges() {
  for (const [id, el] of cards) {
    const b = el.querySelector('.qty-badge');
    const q = state.cart.get(id) || 0;
    b.hidden = !q;
    b.textContent = q;
  }
}

// ---------- carrinho ----------

function addProduct(id, el) {
  const err = add(state.cart, state.products.get(id));
  if (err) return toast(err);
  if (el) { el.classList.remove('pop'); void el.offsetWidth; el.classList.add('pop'); }
  cartChanged();
}

function cartChanged() {
  state.ref = null; // pedido diferente => nova referência
  for (const id of state.disc.items.keys()) if (!state.cart.has(id)) state.disc.items.delete(id);
  if (!state.cart.size) state.disc.order = null;
  renderCart();
  updateBadges();
}

function renderCart() {
  const t = totals(state.cart, state.products, state.disc);
  $('cart-count').textContent = t.units;
  $('cart-total').textContent = brl(t.cents);
  $('fab-count').textContent = t.units;
  $('fab-total').textContent = brl(t.cents);
  $('finish').disabled = !t.units;
  $('clear').disabled = !t.units;
  $('order-disc').disabled = !t.units;
  $('order-disc').classList.toggle('on', !!t.orderDiscount);
  // ponytail: só o ícone (o valor aparece no resumo acima); o carrinho do tablet não tem espaço
  $('order-disc').title = t.orderDiscount ? `Desconto no pedido: −${brl(t.orderDiscount)}` : 'Desconto no pedido';
  const hasDisc = t.gross !== t.cents;
  $('cart-disc').hidden = !hasDisc;
  if (hasDisc) $('cart-disc').replaceChildren(discSummary(t, 'span'));
  if (!t.units) {
    $('cart-items').replaceChildren(h('li', { class: 'cart-empty' }, 'Toque em um produto para adicioná-lo ao pedido.'));
    return;
  }
  $('cart-items').replaceChildren(...t.lines.map(({ p, qty, subtotal, discount, net }) => h('li', { class: 'line' },
    photo(p, 'line-photo'),
    h('div', { class: 'line-info' },
      h('span', { class: 'name' }, p.name),
      h('span', { class: 'price' }, brl(p.price_cents)),
      qty > 1 && !discount ? h('small', {}, 'Subtotal ' + brl(subtotal)) : null,
      h('button', {
        class: 'disc-btn' + (discount ? ' on' : ''), 'aria-label': `Desconto em ${p.name}`,
        onclick: () => openDiscount(`Desconto em ${p.name}`, `Subtotal do item: ${brl(subtotal)}`,
          state.disc.items.get(p.id), (d) => d ? state.disc.items.set(p.id, d) : state.disc.items.delete(p.id)),
      }, discount ? `🏷 −${brl(discount)}` : '🏷')),
    h('div', { class: 'stepper' },
      h('button', { class: 'round minus', 'aria-label': `Diminuir ${p.name}`, onclick: () => { dec(state.cart, p.id); cartChanged(); } }, '−'),
      h('span', { class: 'qty', 'aria-label': 'quantidade' }, qty),
      h('button', { class: 'round plus', 'aria-label': `Aumentar ${p.name}`, disabled: qty >= p.stock, onclick: () => addProduct(p.id) }, '+')),
    h('button', { class: 'icon-btn remove', 'aria-label': `Remover ${p.name}`, onclick: () => { state.cart.delete(p.id); cartChanged(); } }, '✕'))));
}

// fragmento "Subtotal / Desconto nos itens / Desconto no pedido", usado no carrinho e na revisão
function discSummary(t, tag) {
  const itemDisc = t.gross - t.sub;
  return h('div', { class: 'disc-sum' },
    h(tag, {}, 'Subtotal ' + brl(t.gross)),
    itemDisc ? h(tag, { class: 'neg' }, ' · Desc. itens −' + brl(itemDisc)) : null,
    t.orderDiscount ? h(tag, { class: 'neg' }, ' · Desc. pedido −' + brl(t.orderDiscount)) : null);
}

// ---------- desconto ----------

let discApply = null;
let discMode = 'cents';

function setDiscMode(m) {
  discMode = m;
  for (const b of document.querySelectorAll('.disc-mode [data-mode]')) b.setAttribute('aria-checked', String(b.dataset.mode === m));
  $('discount-value').placeholder = m === 'pct' ? 'ex.: 10' : 'ex.: 2,50';
}

function openDiscount(title, base, current, apply) {
  discApply = apply;
  $('discount-title').textContent = title;
  $('discount-base').textContent = base;
  setDiscMode(current && current.pct ? 'pct' : 'cents');
  $('discount-value').value = !current ? '' : current.pct ? String(current.pct).replace('.', ',') : (current.cents / 100).toFixed(2).replace('.', ',');
  $('discount-remove').hidden = !current;
  $('discount-error').hidden = true;
  $('discount').showModal();
  $('discount-value').focus();
}

function applyDiscount() {
  const raw = $('discount-value').value.trim();
  const d = raw ? parseDiscount(raw + (discMode === 'pct' ? '%' : '')) : null;
  if (d === undefined) {
    $('discount-error').textContent = discMode === 'pct' ? '⚠ Informe um percentual entre 0 e 100.' : '⚠ Informe um valor válido, ex.: 2,50.';
    $('discount-error').hidden = false;
    return;
  }
  discApply(d);
  $('discount').close();
  cartChanged();
  if ($('checkout').open) openCheckout();
}

// ---------- pagamento e finalização ----------

function renderPay() {
  for (const group of document.querySelectorAll('[data-pay-group]')) {
    group.replaceChildren(...PAY.map((m) => h('button', {
      type: 'button', role: 'radio', class: 'pay-btn ' + m.id,
      'aria-checked': String(state.payment === m.id),
      onclick: () => { state.payment = m.id; state.ref = null; renderPay(); updateCheckout(); },
    }, h('span', { 'aria-hidden': 'true' }, m.icon), m.label)));
  }
}

function openCheckout() {
  const t = totals(state.cart, state.products, state.disc);
  if (!t.units) { if ($('checkout').open) $('checkout').close(); return; }
  $('review-items').replaceChildren(...t.lines.map(({ p, qty, discount, net }) =>
    h('tr', {}, h('td', {}, p.name), h('td', {}, qty), h('td', {}, brl(p.price_cents)),
      h('td', {}, brl(net), discount ? h('small', {}, `desconto −${brl(discount)}`) : null))));
  // replaceChildren escreve null como o texto "null": só inclui a linha de descontos quando existe
  const foot = [h('tr', {}, h('td', { colspan: 3 }, 'Total'), h('td', {}, brl(t.cents)))];
  if (t.gross !== t.cents) foot.unshift(h('tr', { class: 'sub' }, h('td', { colspan: 4 }, discSummary(t, 'span'))));
  $('review-foot').replaceChildren(...foot);
  $('later-total').textContent = brl(t.cents);
  closeDrawer();
  updateCheckout();
  if (!$('checkout').open) $('checkout').showModal();
}

function updateCheckout() {
  const later = state.payment === 'DEPOIS';
  $('later-box').hidden = !later;
  const nameOk = !later || $('customer').value.trim() !== '';
  $('confirm').disabled = state.sending || !state.payment || !nameOk;
  $('confirm').textContent = state.sending ? 'Registrando…' : later ? 'Registrar como pendente' : 'Confirmar venda';
  $('confirm').classList.toggle('busy', state.sending);
}

async function confirmOrder() {
  if (state.sending) return; // trava toque duplo
  const t = totals(state.cart, state.products, state.disc);
  state.sending = true;
  state.ref ||= newRef();
  updateCheckout();
  $('checkout-error').hidden = true;
  let res, body;
  try {
    res = await fetch('/api/orders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        client_ref: state.ref,
        payment_method: state.payment,
        customer_name: state.payment === 'DEPOIS' ? $('customer').value.trim() : '',
        discount_cents: t.orderDiscount,
        items: t.lines.map(({ p, qty, discount }) => ({ product_id: p.id, quantity: qty, discount_cents: discount })),
      }),
    });
    body = await res.json().catch(() => ({}));
  } catch {
    // não sabemos se o servidor gravou: mantém a mesma referência para a nova tentativa não duplicar
    return checkoutError('Sem resposta do sistema local. Os itens foram mantidos; toque em confirmar novamente.');
  } finally {
    state.sending = false;
    updateCheckout();
  }
  if (res.status === 401) return location.assign('/login');
  if (!res.ok) {
    state.ref = null;
    if (res.status === 409) await loadCatalog(); // estoque mudou: atualiza e ajusta o carrinho
    if (res.status === 409) openCheckout();
    return checkoutError(body.error || 'Não foi possível registrar o pedido.');
  }
  setStatus(true);
  $('checkout').close();
  showDone(body);
  state.cash = null;
  state.cart.clear();
  state.payment = null;
  state.ref = null;
  $('customer').value = '';
  renderPay();
  cartChanged();
  loadCatalog(); // estoque atualizado
}

// ---------- troco (dinheiro) ----------

const NOTES = [500, 1000, 2000, 5000, 10000, 20000];

function openCash() {
  const total = totals(state.cart, state.products, state.disc).cents;
  $('cash-total').textContent = brl(total);
  $('cash-value').value = '';
  const setValue = (c) => { $('cash-value').value = (c / 100).toFixed(2).replace('.', ','); updateCash(); };
  // ponytail: só cédulas que cobrem o total; combinações (2×50…) vão pelo campo
  $('cash-quick').replaceChildren(
    h('button', { type: 'button', class: 'btn', onclick: () => setValue(total) }, 'Valor exato'),
    ...NOTES.filter((n) => n > total).slice(0, 5).map((n) => h('button', { type: 'button', class: 'btn', onclick: () => setValue(n) }, brl(n))));
  updateCash();
  // ponytail: sem foco no campo — no tablet o teclado cobriria o troco e o Confirmar; as cédulas resolvem quase tudo
  $('cash').showModal();
}

function updateCash() {
  const total = totals(state.cart, state.products, state.disc).cents;
  const c = cash($('cash-value').value, total);
  const out = $('cash-change');
  out.className = 'cash-change' + (!c ? '' : c.change < 0 ? ' short' : ' ok');
  out.replaceChildren(!c ? 'Informe o valor recebido'
    : c.change < 0 ? h('strong', {}, `Faltam ${brl(-c.change)}`)
    : h('span', {}, 'Troco: ', h('strong', {}, brl(c.change))));
  $('cash-ok').disabled = !c || c.change < 0;
  return c;
}

function confirmCash() {
  const c = updateCash();
  if (!c || c.change < 0) return;
  state.cash = c;
  $('cash').close();
  confirmOrder();
}

function checkoutError(msg) {
  $('checkout-error').textContent = '⚠ ' + msg;
  $('checkout-error').hidden = false;
}

function showDone(o) {
  const pending = o.status === 'PENDENTE';
  $('done-icon').textContent = pending ? '⏳' : '✔';
  $('done-icon').className = 'done-icon ' + (pending ? 'DEPOIS' : 'DINHEIRO');
  $('done-title').textContent = `Pedido nº ${o.id} registrado`;
  $('done-text').textContent = pending
    ? `PENDENTE — ${brl(o.total_cents)} para pagamento posterior por ${o.customer_name}. Nenhum valor foi recebido.`
    : `PAGO em ${o.payment_method === 'PIX' ? 'PIX' : 'dinheiro'} — ${brl(o.total_cents)}.`;
  if (o.payment_method === 'DINHEIRO' && state.cash) {
    $('done-text').append(h('br'), `Recebido ${brl(state.cash.received)} · `, h('strong', { class: 'change' }, `Troco ${brl(state.cash.change)}`));
  }
  $('done').showModal();
}

// ---------- utilidades de interface ----------

let toastTimer;
function toast(msg) {
  const t = $('toast');
  t.textContent = '⚠ ' + msg;
  t.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.hidden = true; }, 3500);
}

function closeDrawer() { $('cart').classList.remove('open'); }

function tick() {
  const d = new Date();
  $('date').textContent = '📅 ' + d.toLocaleDateString('pt-BR');
  $('time').textContent = '🕒 ' + d.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
}

// ---------- eventos ----------

let searchTimer;
$('search').addEventListener('input', (e) => {
  $('search-clear').hidden = !e.target.value;
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => { state.search = e.target.value; renderGrid(); }, 150);
});
$('search-clear').onclick = () => {
  $('search').value = ''; state.search = ''; $('search-clear').hidden = true; renderGrid(); $('search').focus();
};
$('finish').onclick = () => { $('checkout-error').hidden = true; openCheckout(); };
$('confirm').onclick = () => (state.payment === 'DINHEIRO' ? openCash() : confirmOrder());
$('cash-value').addEventListener('input', updateCash);
$('cash-value').addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); confirmCash(); } });
$('cash-ok').onclick = confirmCash;
$('order-disc').onclick = () => {
  const t = totals(state.cart, state.products, state.disc);
  openDiscount('Desconto no pedido', `Total dos itens: ${brl(t.sub)}`, state.disc.order, (d) => { state.disc.order = d; });
};
for (const b of document.querySelectorAll('.disc-mode [data-mode]')) b.onclick = () => { setDiscMode(b.dataset.mode); $('discount-value').focus(); };
$('discount-apply').onclick = applyDiscount;
$('discount-value').addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); applyDiscount(); } });
$('discount').addEventListener('close', () => {
  if ($('discount').returnValue === 'remove') { discApply(null); cartChanged(); if ($('checkout').open) openCheckout(); }
  $('discount').returnValue = '';
});
$('customer').addEventListener('input', () => { state.ref = null; updateCheckout(); });
$('clear').onclick = () => { if (state.cart.size) $('confirm-clear').showModal(); };
$('confirm-clear').addEventListener('close', () => {
  if ($('confirm-clear').returnValue === 'yes') { state.cart.clear(); state.payment = null; renderPay(); cartChanged(); }
});
$('checkout').addEventListener('cancel', (e) => { if (state.sending) e.preventDefault(); });
$('back').addEventListener('click', (e) => { if (state.sending) e.preventDefault(); });
$('cart-fab').onclick = () => $('cart').classList.add('open');
$('cart-close').onclick = closeDrawer;
window.addEventListener('online', loadCatalog);
document.addEventListener('visibilitychange', () => { if (!document.hidden) loadCatalog(); });

tick();
setInterval(tick, 15000);
renderPay();
renderCart();
$('grid').replaceChildren(h('div', { class: 'empty' }, h('p', {}, 'Carregando catálogo…')));
loadCatalog();
