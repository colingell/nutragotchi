"use strict";

const $ = (id) => document.getElementById(id);
const idleMilliseconds = 120000;
const animations = {
  idle: ["idle_0", "idle_1", "idle_2", "idle_1", "idle_0", "idle_3"],
  feed: ["idle_0", "idle_1", "idle_2", "idle_1"],
  wash: ["bath_0", "bath_1", "bath_3", "bath_1", "bath_4", "bath_2"],
  play: ["sit_0", "sit_1", "sit_2", "sit_1"],
  rest: ["sleep_0", "sleep_1", "sleep_2", "sleep_1"],
  walk: ["idle_0", "walk_1", "idle_0", "walk_2"],
};
const sicknessFrames = ["sick1", "sick2", "sick3", "sick4", "sick5", "sick6"];
const conditionKeys = ["skin", "cognitive", "digestive", "liver", "dental", "stress", "renal", "joint", "urinary", "mobility"];
const welcomeFrames = animations.walk;
const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
let idleTimer;
let tickTimer;
let animationTimer;
let animationEnd;
let welcomeTimer;
let wanderTimer;
let wanderMotion;
let wanderPosition = 0;
let wanderFrom = 0;
let wanderTo = 0;
let wanderFacing = 1;
let generation = 0;
let challengeGeneration = 0;
let pet = null;
let catalogue = [];
let questions = [];
let products = [];
let current = 0;
let stars = 0;
let careCount = 0;
let careBusy = false;
let submitting = false;
let answered = false;
let animation = "idle";
let frame = 0;
let sicknessFrame = 0;

function stopWelcomeAnimation() {
  clearInterval(welcomeTimer);
  welcomeTimer = undefined;
  $("welcome-benny").src = "/art/pet_idle_0.png";
}

function startWelcomeAnimation() {
  stopWelcomeAnimation();
  if (reducedMotion.matches || document.hidden || $("welcome").hidden) return;
  let welcomeFrame = 0;
  welcomeTimer = setInterval(() => {
    welcomeFrame = (welcomeFrame + 1) % welcomeFrames.length;
    $("welcome-benny").src = `/art/pet_${welcomeFrames[welcomeFrame]}.png`;
  }, 200);
}

function shuffle(items) {
  const shuffled = [...items];
  for (let i = shuffled.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [shuffled[i], shuffled[j]] = [shuffled[j], shuffled[i]];
  }
  return shuffled;
}

function setAnimation(name) {
  clearTimeout(animationEnd);
  animation = name;
  frame = 0;
  if (name !== "idle") {
    animationEnd = setTimeout(() => { animation = "idle"; frame = 0; }, 2500);
  }
}

function animate() {
  const frames = animations[animation];
  $("benny").src = `/art/pet_${frames[frame % frames.length]}.png`;
  const sickness = $("sickness");
  if (!sickness.hidden) {
    if (!reducedMotion.matches) sicknessFrame = (sicknessFrame + 1) % sicknessFrames.length;
    sickness.src = `/art/${sicknessFrames[sicknessFrame]}.png`;
  }
  frame++;
}

function stopWandering() {
  if (!wanderMotion) return;
  const progress = wanderMotion.effect.getComputedTiming().progress ?? 0;
  wanderPosition = wanderFrom + (wanderTo - wanderFrom) * progress;
  $("benny").style.transform = `translateX(${wanderPosition}%) scaleX(${wanderFacing})`;
  const sickness = $("sickness"); if (!sickness.hidden) sickness.style.transform = `translateX(${wanderPosition}%) scaleX(${wanderFacing})`;
  wanderMotion.cancel();
  wanderMotion = undefined;
  setAnimation("idle");
  animate();
}

function wander() {
  if (!pet || careBusy || animation !== "idle" || wanderMotion ||
      reducedMotion.matches || document.hidden || $("challenge").open) return;
  wanderFrom = wanderPosition;
  wanderTo = wanderPosition > 0 ? -24 : 24;
  wanderFacing = wanderTo > wanderFrom ? -1 : 1;
  setAnimation("walk");
  animate();
  wanderMotion = $("benny").animate([
    { transform: `translateX(${wanderFrom}%) scaleX(${wanderFacing})` },
    { transform: `translateX(${wanderTo}%) scaleX(${wanderFacing})` },
  ], { duration: 1800, easing: "linear", fill: "forwards" });
  wanderMotion.onfinish = stopWandering;
  wandersickness = $("sickness").animate([
    { transform: `translateX(${wanderFrom}%) scaleX(${wanderFacing})` },
    { transform: `translateX(${wanderTo}%) scaleX(${wanderFacing})` },
  ], { duration: 1800, easing: "linear", fill: "forwards" });
  wandersickness.onfinish = stopWandering;
}

function reset() {
  generation++;
  clearInterval(wanderTimer);
  stopWandering();
  clearTimeout(idleTimer);
  clearTimeout(animationEnd);
  clearInterval(tickTimer);
  clearInterval(animationTimer);
  $("game").hidden = true;
  if ($("challenge").open) $("challenge").close();
  $("welcome").hidden = false;
  startWelcomeAnimation();
  $("start").disabled = false;
  $("start-error").hidden = true;
  pet = null;
  careBusy = false;
  submitting = false;
  $("start").focus();
}

function resetIdleTimer() {
  clearTimeout(idleTimer);
  if ($("game").hidden) return;
  idleTimer = setTimeout(reset, idleMilliseconds);
}

for (const event of ["pointerdown", "keydown"]) {
  document.addEventListener(event, resetIdleTimer);
}

async function requestJSON(url, options) {
  const response = await fetch(url, options);
  if (!response.ok) throw new Error(`Request failed (${response.status})`);
  return response.json();
}

function renderPet() {
  for (const stat of conditionKeys) {
    $(`stat-${stat}`).value = pet[stat];
    $(`value-${stat}`).textContent = `${pet[stat]}%`;
  }
  const sick = conditionKeys.some((condition) => pet[condition] < 50);
  $("sickness").hidden = !sick;
  if (sick) $("sickness").src = `/art/${sicknessFrames[sicknessFrame]}.png`;
}

function setCareDisabled(disabled) {
  document.querySelectorAll("[data-product]").forEach((button) => { button.disabled = disabled; });
}

function renderProducts() {
  $("actions").replaceChildren();
  for (const product of catalogue) {
    const button = document.createElement("button");
    const image = document.createElement("img");
    const text = document.createElement("div");
    const name = document.createElement("strong");
    const description = document.createElement("small");

    button.dataset.product = product.name;
    image.src = product.image;
    image.alt = "";

    text.className = "product-text";
    name.textContent = product.name;
    description.textContent = product.description;
    text.append(name, description);

    button.append(image, text);
    button.addEventListener("click", () => takeCare(product.name));
    $("actions").append(button);
  }
}

async function startGame() {
  const requestGeneration = ++generation;
  $("start").disabled = true;
  $("start-error").hidden = true;
  try {
    const [state, learning, productList] = await Promise.all([
      requestJSON("/api/pet"),
      requestJSON("/api/questions"),
      requestJSON("/api/products"),
    ]);
    if (requestGeneration !== generation) return;
    pet = state;
    catalogue = productList;
    questions = shuffle(learning.questions);
    products = learning.products;
    current = 0;
    stars = 0;
    careCount = 0;
    sicknessFrame = 0;
    careBusy = false;
    $("stars").textContent = "0";
    $("message").textContent = "Benny is happy to meet you!";
    $("learning-hint").textContent = "Take care of Benny, then meet other pets and explore the nutravet range.";
    $("game-error").hidden = true;
    $("welcome").hidden = true;
    stopWelcomeAnimation();
    $("game").hidden = false;
    renderProducts();
    setCareDisabled(false);
    renderPet();
    wanderPosition = 0;
    $("benny").style.transform = "";
    setAnimation("idle");
    animate();
    animationTimer = setInterval(animate, 200);
    wanderTimer = setInterval(wander, 8000);
    tickTimer = setInterval(() => takeCare("tick"), 10000);
    resetIdleTimer();
    $("game-title").focus();
  } catch (error) {
    if (requestGeneration !== generation) return;
    console.error("Could not start Benny's game:", error);
    $("start-error").textContent = "Couldn't start the game. Check that the local kiosk server is running and try again.";
    $("start-error").hidden = false;
    $("start").disabled = false;
  }
}

async function takeCare(action) {
  if (!pet || careBusy) return;
  if (action !== "tick") stopWandering();
  careBusy = true;
  const requestGeneration = generation;
  setCareDisabled(true);
  try {
    const state = await requestJSON("/api/pet/action", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ state: pet, action }),
    });
    if (requestGeneration !== generation) return;
    pet = state;
    renderPet();
    $("game-error").hidden = true;
    if (action !== "tick") {
      const selected = catalogue.find((product) => product.name === action);
      careCount++;
      setAnimation(selected.animation);
      animate();
      $("message").textContent = `${selected.name}: ${selected.description}`;
      if (careCount % 3 === 0) {
        $("learning-hint").textContent = "A new pet story is ready whenever you'd like a learning break!";
      }
    } else if (conditionKeys.some((condition) => pet[condition] < 35)) {
      $("message").textContent = "Benny's game scores are changing. Explore the products to learn about their benefits.";
    }
  } catch (error) {
    if (requestGeneration !== generation) return;
    console.error("Could not update Benny's care:", error);
    $("game-error").textContent = "Couldn't update Benny. Check that the local kiosk server is running and try again.";
    $("game-error").hidden = false;
  } finally {
    if (requestGeneration === generation) {
      careBusy = false;
      setCareDisabled(false);
    }
  }
}

function openChallenge() {
  challengeGeneration++;
  if (current >= questions.length) {
    questions = shuffle(questions);
    current = 0;
  }
  const q = questions[current];
  answered = false;
  submitting = false;
  $("challenge-title").textContent = `Meet ${q.pet}`;
  $("scenario").textContent = q.scenario;
  $("question-title").textContent = q.prompt;
  $("feedback").hidden = true;
  $("challenge-error").hidden = true;
  $("answers").replaceChildren();
  for (const product of shuffle(products)) {
    const button = document.createElement("button");
    button.className = "answer";
    button.textContent = product;
    button.addEventListener("click", () => submitAnswer(product));
    $("answers").append(button);
  }
  $("challenge").showModal();
  $("challenge-title").focus();
}

async function submitAnswer(product) {
  if (submitting || answered) return;
  submitting = true;
  const requestGeneration = generation;
  const requestChallenge = challengeGeneration;
  const buttons = [...$("answers").querySelectorAll("button")];
  buttons.forEach((button) => { button.disabled = true; });
  $("challenge-error").hidden = true;
  try {
    const result = await requestJSON("/api/answer", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ questionId: questions[current].id, product }),
    });
    if (requestGeneration !== generation || requestChallenge !== challengeGeneration || !$("challenge").open) return;
    answered = true;
    current++;
    if (result.correct) stars++;
    $("stars").textContent = stars;
    for (const button of buttons) {
      if (result.answers.includes(button.textContent)) button.classList.add("correct");
      else if (button.textContent === product) button.classList.add("incorrect");
    }
    $("feedback-title").textContent = result.correct ? "Lovely work! You earned a star. ✦" : `A match: ${result.answers.join(" or ")}.`;
    $("explanation").textContent = result.explanation;
    $("feedback").hidden = false;
    $("next").focus();
  } catch (error) {
    if (requestGeneration !== generation || requestChallenge !== challengeGeneration || !$("challenge").open) return;
    console.error("Could not check the answer:", error);
    $("challenge-error").textContent = "Couldn't check your answer. Check that the local kiosk server is running and try again.";
    $("challenge-error").hidden = false;
    buttons.forEach((button) => { button.disabled = false; });
    submitting = false;
  }
}

$("start").addEventListener("click", startGame);
$("end").addEventListener("click", reset);
$("learn").addEventListener("click", openChallenge);
$("close-challenge").addEventListener("click", () => $("challenge").close());
$("next").addEventListener("click", () => $("challenge").close());
$("challenge").addEventListener("close", () => {
  challengeGeneration++;
  if (!$("game").hidden) $("learn").focus();
});
reducedMotion.addEventListener("change", () => {
  startWelcomeAnimation();
  if (reducedMotion.matches) stopWandering();
});
document.addEventListener("visibilitychange", () => {
  startWelcomeAnimation();
  if (document.hidden) stopWandering();
});
startWelcomeAnimation();
