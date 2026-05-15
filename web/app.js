const roomsNode = document.querySelector("#rooms");
const bookingsNode = document.querySelector("#bookings");
const roomSelect = document.querySelector("select[name='room_id']");

async function api(path, options = {}) {
  const response = await fetch(path, {
    headers: {"Content-Type": "application/json"},
    ...options
  });
  if (!response.ok) {
    const body = await response.json().catch(() => ({error: "ошибка"}));
    throw new Error(body.error || "ошибка");
  }
  if (response.status === 204) {
    return null;
  }
  return response.json();
}

function splitEquipment(value) {
  return value.split(",").map(item => item.trim()).filter(Boolean);
}

function toIsoLocal(value) {
  return new Date(value).toISOString();
}

function formatDate(value) {
  return new Intl.DateTimeFormat("ru-RU", {
    day: "2-digit",
    month: "2-digit",
    hour: "2-digit",
    minute: "2-digit"
  }).format(new Date(value));
}

async function loadRooms() {
  const rooms = await api("/api/rooms/");
  roomSelect.innerHTML = "";
  roomsNode.innerHTML = "";
  for (const room of rooms) {
    const option = document.createElement("option");
    option.value = room.id;
    option.textContent = `${room.building}, ${room.name}`;
    roomSelect.append(option);

    const card = document.createElement("article");
    card.className = "card";
    card.innerHTML = `
      <strong>${room.name}</strong>
      <span class="meta">${room.building}, этаж ${room.floor}, мест ${room.capacity}</span>
      <span class="meta">${room.equipment.length ? room.equipment.join(", ") : "без оборудования"}</span>
    `;
    roomsNode.append(card);
  }
}

async function loadBookings() {
  const bookings = await api("/api/bookings/");
  bookingsNode.innerHTML = "";
  for (const booking of bookings) {
    const card = document.createElement("article");
    card.className = "card";
    card.innerHTML = `
      <strong>${booking.title}</strong>
      <span class="status ${booking.status}">${booking.status}</span>
      <span class="meta">${formatDate(booking.starts_at)} - ${formatDate(booking.ends_at)}</span>
      <span class="meta">${booking.organizer}, участников ${booking.participants}</span>
      ${booking.status === "active" ? `<button class="ghost" data-cancel="${booking.id}" type="button">Отменить</button>` : ""}
    `;
    bookingsNode.append(card);
  }
}

async function refresh() {
  await loadRooms();
  await loadBookings();
}

document.querySelector("#room-form").addEventListener("submit", async event => {
  event.preventDefault();
  const data = new FormData(event.currentTarget);
  await api("/api/rooms/", {
    method: "POST",
    body: JSON.stringify({
      name: data.get("name"),
      building: data.get("building"),
      floor: Number(data.get("floor")),
      capacity: Number(data.get("capacity")),
      equipment: splitEquipment(data.get("equipment") || "")
    })
  }).catch(error => alert(error.message));
  event.currentTarget.reset();
  await refresh();
});

document.querySelector("#booking-form").addEventListener("submit", async event => {
  event.preventDefault();
  const data = new FormData(event.currentTarget);
  await api("/api/bookings/", {
    method: "POST",
    body: JSON.stringify({
      room_id: data.get("room_id"),
      title: data.get("title"),
      organizer: data.get("organizer"),
      email: data.get("email"),
      participants: Number(data.get("participants")),
      starts_at: toIsoLocal(data.get("starts_at")),
      ends_at: toIsoLocal(data.get("ends_at"))
    })
  }).catch(error => alert(error.message));
  await refresh();
});

bookingsNode.addEventListener("click", async event => {
  const id = event.target.dataset.cancel;
  if (!id) {
    return;
  }
  await api(`/api/bookings/${id}/cancel`, {method: "PATCH"}).catch(error => alert(error.message));
  await refresh();
});

document.querySelector("#refresh").addEventListener("click", refresh);
refresh().catch(error => console.error(error));
