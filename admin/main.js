const roomListEl = document.getElementById("room-list");
const roomNameInput = document.getElementById("room-name-input");
const roomCreateButton = document.getElementById("room-create-button");
const chatSectionTitle = document.getElementById("chat-section-title");
const chatListEl = document.getElementById("chat-list");

let selectedRoomId = null;

async function fetchJSON(url, options) {
  const res = await fetch(url, options);
  if (!res.ok) {
    throw new Error(`request failed: ${res.status}`);
  }
  return res.status === 204 ? null : res.json();
}

function renderRooms(rooms) {
  roomListEl.innerHTML = "";
  for (const room of rooms) {
    const li = document.createElement("li");

    const selectButton = document.createElement("button");
    selectButton.textContent = `${room.name} (id: ${room.id})`;
    selectButton.addEventListener("click", () =>
      selectRoom(room.id, room.name),
    );
    li.appendChild(selectButton);

    const deleteButton = document.createElement("button");
    deleteButton.textContent = "削除";
    deleteButton.addEventListener("click", () => deleteRoom(room.id));
    li.appendChild(deleteButton);

    roomListEl.appendChild(li);
  }
}

async function updateRooms() {
  try {
    const rooms = await fetchJSON("/api/rooms");
    renderRooms(rooms);
  } catch (err) {
    console.error(err);
  }
}

async function createRoom() {
  const name = roomNameInput.value.trim();
  if (!name) {
    return;
  }

  try {
    await fetchJSON("/api/admin/rooms", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name }),
    });
    roomNameInput.value = "";
    await updateRooms();
  } catch (err) {
    console.error(err);
  }
}

async function deleteRoom(roomId) {
  if (!confirm("このルームを削除しますか？")) {
    return;
  }

  try {
    await fetchJSON(`/api/admin/rooms/${roomId}`, { method: "DELETE" });
    if (selectedRoomId === roomId) {
      selectedRoomId = null;
      chatSectionTitle.textContent = "投稿一覧";
      chatListEl.innerHTML = "";
    }
    await updateRooms();
  } catch (err) {
    console.error(err);
  }
}

function renderChats(chats) {
  chatListEl.innerHTML = "";
  for (const chat of chats) {
    const li = document.createElement("li");

    const text = document.createElement("span");
    text.textContent = chat.name
      ? `${chat.name}: ${chat.content}`
      : chat.content;
    li.appendChild(text);

    const deleteButton = document.createElement("button");
    deleteButton.textContent = "削除";
    deleteButton.addEventListener("click", () => deleteChat(chat.id));
    li.appendChild(deleteButton);

    chatListEl.appendChild(li);
  }
}

async function updateChats() {
  if (selectedRoomId === null) {
    return;
  }

  try {
    const data = await fetchJSON(`/api/rooms/${selectedRoomId}/chats`);
    renderChats(data.chats);
  } catch (err) {
    console.error(err);
  }
}

async function deleteChat(chatId) {
  if (!confirm("この投稿を削除しますか？")) {
    return;
  }

  try {
    await fetchJSON(`/api/admin/rooms/${selectedRoomId}/chats/${chatId}`, {
      method: "DELETE",
    });
    await updateChats();
  } catch (err) {
    console.error(err);
  }
}

function selectRoom(roomId, roomName) {
  selectedRoomId = roomId;
  chatSectionTitle.textContent = `投稿一覧: ${roomName} (id: ${roomId})`;
  updateChats();
}

roomCreateButton.addEventListener("click", createRoom);
roomNameInput.addEventListener("keydown", (e) => {
  if (e.key === "Enter") {
    e.preventDefault();
    createRoom();
  }
});

updateRooms();
setInterval(() => {
  updateRooms();
  updateChats();
}, 1000);
