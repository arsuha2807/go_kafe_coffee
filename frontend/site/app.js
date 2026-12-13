const $ = selector => document.querySelector(selector)
const icons = {
  bag: 'M5 7h14l2 14H3L5 7ZM9 9V6a3 3 0 0 1 6 0v3',
  search: 'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0Zm-2 5 6 6',
  plus: 'M5 12h14M12 5v14',
  minus: 'M5 12h14',
  close: 'M6 6l12 12M6 18 18 6',
  refresh: 'M20 5v5h-5M4 19v-5h5M4 9a8 8 0 0 1 15-1l1 2M4 14l1 2a8 8 0 0 0 15-1',
  edit: 'M4 16 16 4q2-2 4 0t0 4L8 20l-5 1 1-5ZM14 6l4 4',
  trash: 'M4 6h16M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7',
  coffee: 'M3 9h14v5a6 6 0 0 1-6 6H9a6 6 0 0 1-6-6ZM17 10h2a3 3 0 0 1 0 6h-2M6 3v2m4-2v2m4-2v2',
  cake: 'M3 11l9-7q8 1 9 7H3v9h18v-9M3 15q3-2 6 0t6 0t6 0'
}

function icon(key) {
  return `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${icons[key]}"/></svg>`
}

document.querySelectorAll('[data-icon]').forEach(el => el.innerHTML = icon(el.dataset.icon))

const statuses = {created: 'Новые', preparing: 'Готовятся', ready: 'Готовы'}
const cart = $('#cart')
const editor = $('#editor')
const form = $('form')
let basket = JSON.parse(localStorage.getItem('coffee-cart') || '{}')
let menu = []
let orders = []
let category = 'Все'
let statusFilter = 'all'
let page = ''
let noticeTimer

function money(kopecks) {
  return (kopecks / 100).toLocaleString('ru-RU', {maximumFractionDigits: 2}) + ' ₽'
}

function escapeName(name) {
  return name.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

function photoNumber(name) {
  const names = [/капуч|каппуч|cappuc/i, /американ|фильтр|americano/i, /печен|куки|cookie/i,
    /эспресс|espresso|кофе/i, /латте|латтэ|раф|latte|флэт|какао/i, /круас|выпеч|булоч/i,
    /айс|холодн|iced/i, /чизкейк|торт|пирог|десерт|кекс|брауни/i, /чай|tea|матча/i]
  if (/айс|холодн|iced/i.test(name)) return 6
  return names.findIndex(pattern => pattern.test(name))
}

function photo(name) {
  const index = photoNumber(name)
  if (index < 0) return '<div class="photo unknown"></div>'
  return `<div class="photo" style="--x:${index % 3 * 50}%;--y:${Math.floor(index / 3) * 50}%"></div>`
}

function isDessert(name) {
  return [2, 5, 7].includes(photoNumber(name)) || /маффин|пирож|эклер|донат|тирамису|вафл|шоколадка/i.test(name)
}

async function api(path, method = 'GET', body) {
  const response = await fetch('/api/' + path, {
    method,
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify(body)
  })
  if (response.status === 409) throw new Error('Данные изменились. Обновите страницу и проверьте заказ.')
  if (response.status === 400) throw new Error('Проверьте введённые данные.')
  if (!response.ok) throw new Error('Сервис недоступен. Попробуйте позже.')
  return response.json()
}

function message(error) {
  return error instanceof TypeError ? 'Нет связи с сервером. Проверьте подключение.' : error.message
}

function notify(text) {
  clearTimeout(noticeTimer)
  $('#notice').textContent = text
  $('#notice').hidden = false
  noticeTimer = setTimeout(() => $('#notice').hidden = true, 4000)
}

function tabs(element, options, selected, onSelect) {
  element.innerHTML = Object.entries(options).map(([key, title]) =>
    `<button data-key="${key}" aria-pressed="${selected === key}">${title}</button>`).join('')
  element.onclick = event => {
    const button = event.target.closest('button')
    if (button) onSelect(button.dataset.key)
  }
}

function counter(item) {
  const count = basket[item.id] || 0
  if (!count) return `<button class="plus" data-more="${item.id}" aria-label="Добавить в корзину">${icon('plus')}</button>`
  return `<div class="counter">
    <button data-less="${item.id}" aria-label="Уменьшить">${icon('minus')}</button>
    <b>${count}</b>
    <button data-more="${item.id}" aria-label="Увеличить" ${count >= 1000 ? 'disabled' : ''}>${icon('plus')}</button>
  </div>`
}

function showMenu() {
  tabs($('#categories'), {Все: 'Все', Напитки: icon('coffee') + 'Напитки', Десерты: icon('cake') + 'Десерты'}, category, key => {
    category = key
    showMenu()
  })
  const query = $('#query').value.toLowerCase().trim()
  const items = menu.filter(item => {
    if (!item.available || !item.name.toLowerCase().includes(query)) return false
    return category === 'Все' || (category === 'Десерты') === isDessert(item.name)
  })
  $('#products').innerHTML = items.map(item => `
    <article>
      ${photo(item.name)}
      <div class="details">
        <h3>${escapeName(item.name)}</h3>
        <div class="row"><strong>${money(item.price_kopecks)}</strong>${counter(item)}</div>
      </div>
    </article>`).join('') || '<p class="empty">Нет подходящих позиций</p>'
}

function updateCount() {
  $('#count').textContent = Object.values(basket).reduce((total, count) => total + count, 0)
  localStorage.setItem('coffee-cart', JSON.stringify(basket))
}

function basketItems() {
  return menu.filter(item => basket[item.id])
}

function showCart() {
  const items = basketItems()
  const total = items.reduce((sum, item) => sum + item.price_kopecks * basket[item.id], 0)
  $('#lines').innerHTML = items.map(item => `
    <div class="line">
      ${photo(item.name)}
      <div class="grow"><b>${escapeName(item.name)}</b>
        <small>${item.available ? money(item.price_kopecks) : 'Нет в наличии'}</small>
      </div>
      ${counter(item)}
      <button data-delete="${item.id}" aria-label="Удалить из корзины">${icon('trash')}</button>
    </div>`).join('') || '<p class="empty">Корзина пока пуста</p>'
  $('#checkout').textContent = total ? 'Оформить заказ · ' + money(total) : 'Перейти в меню'
  $('#checkout').disabled = items.some(item => !item.available)
  $('#cart [role=alert]').textContent = $('#checkout').disabled ? 'Уберите недоступные позиции из корзины.' : ''
}

function changeQuantity(event) {
  const button = event.target.closest('[data-more], [data-less], [data-delete]')
  if (!button || $('#checkout').dataset.busy) return
  const {more, less, delete: remove} = button.dataset
  const id = more || less || remove
  if (more && !basket[id] && Object.keys(basket).length >= 100) return notify('В заказе может быть до 100 разных позиций')
  basket[id] = (basket[id] || 0) + (more ? 1 : -1)
  if (remove || basket[id] <= 0) delete basket[id]
  updateCount()
  if (page === 'menu') showMenu()
  if (cart.open) showCart()
}

$('#products').onclick = changeQuantity
$('#lines').onclick = changeQuantity
$('#query').oninput = showMenu
$('#bag').onclick = async () => {
  try {
    menu = await api('menu')
    if (page === 'menu') showMenu()
    for (const id of Object.keys(basket)) {
      if (!menu.some(item => item.id === id)) delete basket[id]
    }
    updateCount()
    showCart()
    cart.showModal()
  } catch (error) {
    notify(message(error))
  }
}

$('#checkout').onclick = async () => {
  const items = basketItems().map(item => ({item_id: item.id, quantity: basket[item.id]}))
  if (!items.length) {
    cart.close()
    location.hash = 'menu'
    return
  }
  const button = $('#checkout')
  button.disabled = true
  button.dataset.busy = '1'
  try {
    const order = await api('orders', 'POST', {items})
    basket = {}
    updateCount()
    cart.close()
    statusFilter = 'all'
    notify('Заказ №' + order.id + ' принят · ' + money(order.total_kopecks))
    if (page === 'orders') loadPage()
    else location.hash = 'orders'
  } catch (error) {
    $('#cart [role=alert]').textContent = message(error)
  } finally {
    button.disabled = false
    delete button.dataset.busy
  }
}

function showOrders() {
  tabs($('#statuses'), {all: 'Все', ...statuses}, statusFilter, key => {
    statusFilter = key
    showOrders()
  })
  const filtered = orders.filter(order => statusFilter === 'all' || statusFilter === order.status)
  $('#queue').innerHTML = filtered.map(order => {
    const next = order.status === 'created' ? 'preparing' : 'ready'
    const label = next === 'preparing' ? 'Начать готовить' : 'Заказ готов'
    const state = {created: 'Новый', preparing: 'Готовится', ready: 'Готов'}[order.status]
    const date = new Date(order.created_at).toLocaleString('ru-RU', {dateStyle:'short', timeStyle:'short'})
    return `<article class="ticket sheet">
      <div class="row"><h3>Заказ №${order.id}</h3><span class="state ${order.status}">${state}</span></div>
      <small>${date}</small>
      <div class="contents">${order.items.map(item => `
        <div class="row"><span>${escapeName(item.name)} × ${item.quantity}</span>
        <span>${money(item.quantity * item.price_kopecks)}</span></div>`).join('')}</div>
      <div class="row"><strong>${money(order.total_kopecks)}</strong>
        ${order.status === 'ready' ? '' : `<button class="primary" data-order="${order.id}" data-next="${next}">${label}</button>`}
      </div>
    </article>`
  }).join('') || '<p class="empty">Заказов пока нет</p>'
}

$('#queue').onclick = async event => {
  const button = event.target.closest('[data-order]')
  if (!button) return
  button.disabled = true
  try {
    await api('orders/' + button.dataset.order + '/status', 'PATCH', {status: button.dataset.next})
    await loadPage()
  } catch (error) {
    notify(message(error))
    button.disabled = false
  }
}

function showAdmin() {
  $('#inventory').innerHTML = menu.map(item => `
    <div class="line">
      ${photo(item.name)}
      <div class="grow"><b>${escapeName(item.name)}</b><small>№ ${item.id} · ${item.available ? 'В наличии' : 'Нет в наличии'}</small></div>
      <b>${money(item.price_kopecks)}</b>
      <button class="outline" aria-label="Изменить позицию ${item.id}" data-edit="${item.id}">${icon('edit')}</button>
    </div>`).join('') || '<p class="empty">Добавьте первую позицию</p>'
}

function edit(item) {
  form.dataset.id = item?.id || ''
  $('#edit-title').textContent = item ? 'Изменить позицию' : 'Новая позиция'
  form.elements.title.value = item?.name || ''
  form.elements.price.value = item ? item.price_kopecks / 100 : ''
  form.elements.available.checked = item?.available ?? true
  $('#editor [role=alert]').textContent = ''
  editor.showModal()
}

$('#add').onclick = () => edit()
$('#inventory').onclick = event => {
  const button = event.target.closest('[data-edit]')
  if (button) edit(menu.find(item => item.id === button.dataset.edit))
}

form.onsubmit = async event => {
  event.preventDefault()
  const id = form.dataset.id
  const body = {
    name: form.elements.title.value.trim(),
    price_kopecks: Math.round(form.elements.price.valueAsNumber * 100),
    available: form.elements.available.checked
  }
  const button = $('form button')
  button.disabled = true
  try {
    await api(id ? 'menu/items/' + id : 'menu/items', id ? 'PUT' : 'POST', body)
    editor.close()
    notify('Меню обновлено')
    await loadPage()
  } catch (error) {
    $('#editor [role=alert]').textContent = message(error)
  } finally {
    button.disabled = false
  }
}

function showStats(items) {
  const maximum = Number(items[0]?.ordered_quantity) || 1
  const total = items.reduce((sum, item) => sum + Number(item.ordered_quantity), 0)
  $('#ranking').innerHTML = `<div class="row"><h3>Заказано за всё время</h3><strong>${total} шт.</strong></div>` +
    items.map(item => `<div class="line">
      <div class="grow">${escapeName(item.name)} <small>№ ${item.item_id}</small></div>
      <meter min="0" max="${maximum}" value="${item.ordered_quantity}" aria-label="Заказано"></meter>
      <b>${item.ordered_quantity} шт.</b>
    </div>`).join('')
}

let requestNumber = 0

async function loadPage() {
  const request = ++requestNumber
  const hash = location.hash.slice(1)
  page = ['orders', 'stats', 'admin'].includes(hash) ? hash : 'menu'
  for (const section of document.querySelectorAll('main section')) section.hidden = section.id !== 'page-' + page
  for (const link of document.querySelectorAll('nav a')) {
    if (link.hash === '#' + page) link.setAttribute('aria-current', 'page')
    else link.removeAttribute('aria-current')
  }
  const target = $({menu:'#products', orders:'#queue', admin:'#inventory', stats:'#ranking'}[page])
  const path = {menu:'menu', orders:'orders', admin:'menu', stats:'menu/stats'}[page]
  target.setAttribute('aria-busy', 'true')
  $('#error').hidden = true
  try {
    const data = await api(path)
    if (request !== requestNumber) return
    if (page === 'orders') {
      orders = data
      showOrders()
    } else if (page === 'stats') {
      showStats(data)
    } else {
      menu = data
      if (page === 'menu') showMenu()
      else showAdmin()
    }
  } catch (error) {
    if (request !== requestNumber) return
    target.innerHTML = ''
    $('#error').hidden = false
    $('#error').innerHTML = 'Не удалось загрузить данные. <button class="outline">Повторить</button>'
    $('#error button').onclick = loadPage
  } finally {
    target.removeAttribute('aria-busy')
  }
}

document.querySelectorAll('.close').forEach(button => button.onclick = () => button.closest('dialog').close())
document.querySelectorAll('.reload').forEach(button => button.onclick = loadPage)
window.onhashchange = () => {
  window.scrollTo(0, 0)
  loadPage()
}
updateCount()
loadPage()
