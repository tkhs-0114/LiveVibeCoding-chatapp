const ROOM_ID = 1;

const usernameInput = document.getElementById("username-input");
const commentInput = document.getElementById("comment-input");
const submitButton = document.getElementById("comment-submit");
const commentList = document.getElementById("comment-list");

function renderChats(chats) {
  commentList.innerHTML = "";
  for (const chat of chats) {
    const li = document.createElement("li");
    li.textContent = chat.name ? `${chat.name}: ${chat.content}` : chat.content;
    commentList.appendChild(li);
  }
}

async function updateChats() {
  try {
    const res = await fetch(`/api/rooms/${ROOM_ID}/chats`);
    if (!res.ok) {
      throw new Error(`failed to fetch chats: ${res.status}`);
    }
    const data = await res.json();
    renderChats(data.chats);
  } catch (err) {
    console.error(err);
  }
}

async function sendComment() {
  const username = usernameInput.value.trim();
  const comment = commentInput.value.trim();
  if (!comment) {
    return;
  }

  const res = await fetch(`/api/rooms/${ROOM_ID}/chats`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ type: "text", name: username, content: comment }),
  });

  if (!res.ok) {
    console.error(`failed to send comment: ${res.status}`);
    return;
  }

  commentInput.value = "";
  await updateChats();
}

submitButton.addEventListener("click", sendComment);
commentInput.addEventListener("keydown", (e) => {
  if (e.key === "Enter" && !e.shiftKey) {
    e.preventDefault();
    sendComment();
  }
});

updateChats();
setInterval(updateChats, 1000);
