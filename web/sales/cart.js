// Lógica pura do carrinho (sem DOM), testada em cart.test.mjs.
// cart: Map<productId, quantidade>. products: Map<productId, produto do catálogo>.

// add devolve null em caso de sucesso, ou o motivo da recusa.
export function add(cart, p) {
  if (!p || p.stock <= 0) return `${p ? p.name : 'Produto'} está sem estoque.`;
  const q = cart.get(p.id) || 0;
  if (q >= p.stock) return `Só há ${p.stock} unidade(s) de ${p.name} em estoque.`;
  cart.set(p.id, q + 1);
  return null;
}

// dec remove a linha ao chegar a zero (comportamento único, sem confirmação).
export function dec(cart, id) {
  const q = (cart.get(id) || 0) - 1;
  if (q > 0) cart.set(id, q);
  else cart.delete(id);
}

// parseDiscount lê "10%", "2,50", "R$ 2,50". Vazio → null (sem desconto); inválido → undefined.
export function parseDiscount(text) {
  const t = String(text).replace(/R\$|\s/gi, '');
  if (!t) return null;
  const m = /^(\d+(?:[.,]\d{1,2})?)(%?)$/.exec(t);
  if (!m) return undefined;
  const n = Number(m[1].replace(',', '.'));
  if (m[2]) return n > 0 && n <= 100 ? { pct: n } : undefined;
  return n > 0 ? { cents: Math.round(n * 100) } : undefined;
}

// cash lê o valor recebido em dinheiro ("50", "20,50", "R$ 20") e calcula o troco; troco < 0 = falta dinheiro.
// Inválido ou vazio → null.
export function cash(text, total) {
  const d = parseDiscount(text);
  return d?.cents ? { received: d.cents, change: d.cents - total } : null;
}

// valor do desconto em centavos, nunca maior que a base
export function discountCents(d, base) {
  if (!d) return 0;
  return Math.min(base, d.pct ? Math.round((base * d.pct) / 100) : d.cents);
}

// disc: { items: Map<productId, desconto>, order: desconto|null } (desconto = retorno de parseDiscount)
export function totals(cart, products, disc = { items: new Map(), order: null }) {
  let units = 0, gross = 0, sub = 0;
  const lines = [];
  for (const [id, qty] of cart) {
    const p = products.get(id);
    if (!p) continue;
    const subtotal = p.price_cents * qty;
    const discount = discountCents(disc.items.get(id), subtotal);
    units += qty;
    gross += subtotal;
    sub += subtotal - discount;
    lines.push({ p, qty, subtotal, discount, net: subtotal - discount });
  }
  // ponytail: desconto não pode zerar o pedido (o servidor recusa); limite = total - 1 centavo
  const orderDiscount = discountCents(disc.order, Math.max(sub - 1, 0));
  return { units, gross, sub, orderDiscount, cents: sub - orderDiscount, lines };
}

// reconcile ajusta o carrinho a um catálogo recém-carregado: remove produtos
// indisponíveis e limita a quantidade ao estoque. Devolve avisos para o operador.
export function reconcile(cart, products) {
  const notes = [];
  for (const [id, qty] of cart) {
    const p = products.get(id);
    if (!p || p.stock <= 0) {
      cart.delete(id);
      notes.push(`${p ? p.name : 'Um produto'} ficou indisponível e saiu do pedido.`);
    } else if (qty > p.stock) {
      cart.set(id, p.stock);
      notes.push(`${p.name}: quantidade ajustada para ${p.stock} (estoque atual).`);
    }
  }
  return notes;
}

export function brl(cents) {
  const s = (Math.abs(cents) / 100).toFixed(2).split('.');
  s[0] = s[0].replace(/\B(?=(\d{3})+(?!\d))/g, '.');
  return (cents < 0 ? '-' : '') + 'R$ ' + s.join(',');
}

// Busca sem acento e sem diferenciar maiúsculas.
export const norm = (s) => s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase().trim();

export function newRef() {
  const b = new Uint8Array(16);
  crypto.getRandomValues(b); // funciona também fora de contexto seguro (http na rede local)
  return Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('');
}
