// node --test web/sales/
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { add, dec, totals, reconcile, brl, norm, newRef, parseDiscount, cash } from './cart.js';

const P = (id, price, stock, name = 'P' + id) => ({ id, price_cents: price, stock, name });

test('adiciona, incrementa sem duplicar e respeita estoque', () => {
  const cart = new Map();
  const p = P(1, 1500, 2);
  assert.equal(add(cart, p), null);
  assert.equal(add(cart, p), null);
  assert.match(add(cart, p), /Só há 2/);
  assert.equal(cart.get(1), 2);
  assert.equal(cart.size, 1);
});

test('produto sem estoque é recusado', () => {
  const cart = new Map();
  assert.match(add(cart, P(1, 100, 0)), /sem estoque/);
  assert.equal(cart.size, 0);
});

test('decrementar até zero remove a linha', () => {
  const cart = new Map([[1, 2]]);
  dec(cart, 1);
  assert.equal(cart.get(1), 1);
  dec(cart, 1);
  assert.equal(cart.has(1), false);
});

test('totais e subtotais', () => {
  const products = new Map([[1, P(1, 1500, 9)], [2, P(2, 1000, 9)], [3, P(3, 600, 9)]]);
  const cart = new Map([[1, 1], [2, 2], [3, 1]]);
  const t = totals(cart, products);
  assert.equal(t.units, 4);
  assert.equal(t.cents, 1500 + 2000 + 600);
  assert.equal(t.lines[1].subtotal, 2000);
});

test('reconcile remove indisponível e limita ao estoque', () => {
  const products = new Map([[1, P(1, 100, 1)], [2, P(2, 100, 0)]]);
  const cart = new Map([[1, 3], [2, 1], [3, 1]]);
  const notes = reconcile(cart, products);
  assert.deepEqual([...cart], [[1, 1]]);
  assert.equal(notes.length, 3);
});

test('formatação BRL', () => {
  assert.equal(brl(3100), 'R$ 31,00');
  assert.equal(brl(5), 'R$ 0,05');
  assert.equal(brl(123456789), 'R$ 1.234.567,89');
});

test('busca ignora acentos e caixa', () => {
  assert.ok(norm('Hambúrguer').includes(norm('hambur')));
});

test('referência de pedido é única', () => {
  assert.notEqual(newRef(), newRef());
  assert.equal(newRef().length, 32);
});

test('lê desconto em R$ ou %', () => {
  assert.deepEqual(parseDiscount('2,50'), { cents: 250 });
  assert.deepEqual(parseDiscount('R$ 1'), { cents: 100 });
  assert.deepEqual(parseDiscount('10%'), { pct: 10 });
  assert.equal(parseDiscount(''), null);
  assert.equal(parseDiscount('abc'), undefined);
  assert.equal(parseDiscount('150%'), undefined);
  assert.equal(parseDiscount('0'), undefined);
});

test('totais com desconto no item e no pedido', () => {
  const products = new Map([[1, P(1, 1000, 9)], [2, P(2, 500, 9)]]);
  const cart = new Map([[1, 3], [2, 1]]);
  const t = totals(cart, products, { items: new Map([[1, { pct: 10 }], [2, { cents: 9999 }]]), order: { cents: 200 } });
  assert.equal(t.gross, 3500);
  assert.equal(t.lines[0].discount, 300);
  assert.equal(t.lines[1].discount, 500); // limitado ao subtotal
  assert.equal(t.sub, 2700);
  assert.equal(t.cents, 2500);
  const all = totals(cart, products, { items: new Map(), order: { pct: 100 } });
  assert.equal(all.cents, 1); // nunca zera
});

test('troco do pagamento em dinheiro', () => {
  assert.deepEqual(cash('50', 3250), { received: 5000, change: 1750 });
  assert.deepEqual(cash('R$ 32,50', 3250), { received: 3250, change: 0 });
  assert.deepEqual(cash('20', 3250), { received: 2000, change: -1250 });
  assert.equal(cash('', 3250), null);
  assert.equal(cash('10%', 3250), null);
  assert.equal(cash('abc', 3250), null);
});
