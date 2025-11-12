var chatConnection = new WebSocket("ws://localhost:3000/ws/message");

function handleOpenConnection(message, cb) {
  return function (event) {
    console.log(message);
    cb();
  };
}

function sendMessage() {
  if (chatConnection.readyState !== WebSocket.OPEN) {
    return;
  }

  const form = document.getElementById("chat-form");

  form.addEventListener("submit", function (formEvent) {
    formEvent.preventDefault();

    const formData = new FormData(form);

    chatConnection.send(formData.get("message"));

    const chatInput = document.getElementById("chat-input");
    chatInput.value = "";

    const clientMessage = document.querySelector(".chat-messages");
    clientMessage.innerHTML += `<div class="message user"><p>${formData.get(
      "message"
    )}</p></div>`;
  });
}

chatConnection.onopen = handleOpenConnection(
  "Connected to WebSocket server chat route",
  sendMessage
);

chatConnection.onmessage = function (event) {
  console.log("Message received from server: " + event.data);
  if (chatConnection.readyState !== WebSocket.OPEN) {
    return;
  }

  const serverMessage = document.querySelector(".chat-messages");
  serverMessage.innerHTML += `<div class="message assistant"><p>${event.data}</p></div>`;
};

// var notificationConnection = new WebSocket(
//   "ws://localhost:3000/ws/notification"
// );

// notificationConnection.onopen = handleOpenConnection(
//   "Connected to WebSocket server notification route",
//   sendMessage
// );

// notificationConnection.onmessage = function (event) {};
