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
const clinicNurseFrames = ["/art/clinic/nurse_0.png", "/art/clinic/nurse_1.png"];
const conditionKeys = ["skin", "cognitive", "digestive", "liver", "dental", "stress", "renal", "joint", "urinary", "mobility"];
const welcomeFrames = animations.walk;
const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
let idleTimer;
let tickTimer;
let animationTimer;
let animationEnd;
let welcomeTimer;
let clinicNurseTimer;
let wanderTimer;
let wanderMotion;
let wanderPosition = 0;
let wanderFrom = 0;
let wanderTo = 0;
let wanderFacing = 1;
let generation = 0;
let challengeGeneration = 0;
let clinicGeneration = 0;
let pet = null;
let catalogue = [];
let questions = [];
let products = [];
let clinicPatients = [];
let clinicProductsList = [];
let current = 0;
let clinicCurrent = 0;
let stars = 0;
let clinicScore = 0;
let careCount = 0;
let careBusy = false;
let submitting = false;
let answered = false;
let clinicSubmitting = false;
let animation = "idle";
let frame = 0;
let sicknessFrame = 0;
let clinicNurseFrame = 0;

function stopWelcomeAnimation() {
  clearInterval(welcomeTimer);
  welcomeTimer = undefined;
  $("welcome-benny").src = "/art/pet_idle_0.png";
}

function startWelcomeAnimation() {
  stopWelcomeAnimation();
  if (reducedMotion.matches || document.hidden || $("welcome").hidden || $("welcome-polly").hidden) return;
  let welcomeFrame = 0;
  welcomeTimer = setInterval(() => {
    welcomeFrame = (welcomeFrame + 1) % welcomeFrames.length;
    $("welcome-benny").src = `/art/pet_${welcomeFrames[welcomeFrame]}.png`;
  }, 200);
}

function startClinicNurseAnimation() {
  clearInterval(clinicNurseTimer);
  clinicNurseTimer = undefined;
  clinicNurseFrame = 0;
  $("clinic-nurse").src = clinicNurseFrames[clinicNurseFrame];
  if (reducedMotion.matches || document.hidden || $("clinic").hidden) return;
  clinicNurseTimer = setInterval(() => {
    clinicNurseFrame = (clinicNurseFrame + 1) % clinicNurseFrames.length;
    $("clinic-nurse").src = clinicNurseFrames[clinicNurseFrame];
  }, 500);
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
  wandersickness = $("sickness");
  if (!sickness.hidden) {
    sickness.animate([
      { transform: `translateX(${wanderFrom}%) scaleX(${wanderFacing})` },
      { transform: `translateX(${wanderTo}%) scaleX(${wanderFacing})` },
    ], { duration: 1800, easing: "linear", fill: "forwards" });
  }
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
  $("welcome-polly").hidden = false;
  startWelcomeAnimation();
  startClinicNurseAnimation();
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
    $("welcome-polly").hidden = true;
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
      if (selected) {
        careCount++;
        setAnimation(selected.animation || "idle");
        animate();
        $("message").textContent = `${selected.name}: ${selected.description}`;
        if (careCount % 3 === 0) {
          $("learning-hint").textContent = "A new pet story is ready whenever you'd like a learning break!";
        }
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
async function startClinic() {
  const requestGeneration = ++generation;
  clinicGeneration++;
  $("start-clinic").disabled = true;
  $("start-error").hidden = true;
  try {
    const [clinicData, productList] = await Promise.all([
      requestJSON("/api/clinic"),
      requestJSON("/api/products"),
    ]);
    if (requestGeneration !== generation) return;
    clinicPatients = clinicData.patients;
    clinicProductsList = productList;
    clinicCurrent = 0;
    clinicScore = 0;
    clinicSubmitting = false;
    $("clinic-score").textContent = "0";
    $("game-error").hidden = true;
    $("welcome").hidden = true;
    $("welcome-polly").hidden = true;
    stopWelcomeAnimation();
    $("clinic").hidden = false;
    startClinicNurseAnimation();
    $("clinic-game-error").hidden = true;
    renderClinicPatient();
    renderClinicProducts();
    $("clinic-title").focus();
    resetIdleTimer();
  } catch (error) {
    if (requestGeneration !== generation) return;
    console.error("Could not start clinic:", error);
    $("start-error").textContent = "Couldn't start the clinic. Check that the local kiosk server is running and try again.";
    $("start-error").hidden = false;
    $("start-clinic").disabled = false;
  }
}

function renderClinicPatient() {
  if (clinicCurrent >= clinicPatients.length) return;
  const patient = clinicPatients[clinicCurrent];
  $("patient-name").textContent = patient.name;
  $("patient-symptom").textContent = patient.symptom;
  $("patient-sprite").src = patient.sprite;
}



function renderClinicProducts() {
  $("clinic-actions").replaceChildren();
  for (const product of shuffle(clinicProductsList)) {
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
    button.addEventListener("click", () => submitClinicGuess(product.name));
    $("clinic-actions").append(button);
  }
}

function resetClinic() {
  clinicGeneration++;
  $("clinic").hidden = true;
  startClinicNurseAnimation();
  if ($("clinic-result").open) $("clinic-result").close();
  if ($("clinic-summary").open) $("clinic-summary").close();
  $("welcome").hidden = false;
  $("welcome-polly").hidden = false;
  startWelcomeAnimation();
  $("start-clinic").disabled = false;
  $("start-error").hidden = true;
  $("start-clinic").focus();
}

async function submitClinicGuess(product) {
  if (clinicSubmitting || clinicCurrent >= clinicPatients.length) return;
  clinicSubmitting = true;
  const requestGeneration = generation;
  const requestClinic = clinicGeneration;
  const buttons = [...$("clinic-actions").querySelectorAll("button")];
  buttons.forEach((button) => { button.disabled = true; });
  $("clinic-game-error").hidden = true;
  try {
    const result = await requestJSON("/api/clinic/guess", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ patientId: clinicPatients[clinicCurrent].id, product }),
    });
    if (requestGeneration !== generation || requestClinic !== clinicGeneration || $("clinic").hidden) return;
    if (result.correct) clinicScore++;
    $("clinic-score").textContent = `${clinicScore}`;
    for (const button of buttons) {
      if (result.answers && result.answers.includes(button.textContent.trim())) button.classList.add("correct");
      else if (button.textContent.trim() === product) button.classList.add("incorrect");
    }
    $("clinic-result-title").textContent = result.correct ? "Perfect diagnosis! 🏥" : "Not quite right, but here's the answer:";
    $("clinic-result-explanation").textContent = result.explanation || (result.hint ? `Hint: ${result.hint}` : "");
    if (result.hint && !result.correct) {
      $("clinic-hint-text").textContent = result.hint;
      $("clinic-result-hint").hidden = false;
    } else {
      $("clinic-result-hint").hidden = true;
    }
    clinicCurrent++;
    if (clinicCurrent >= clinicPatients.length) {
      $("clinic-result-next").textContent = "See results";
    }
    $("clinic-result").showModal();
    $("clinic-result-title").focus();
  } catch (error) {
    if (requestGeneration !== generation || requestClinic !== clinicGeneration || $("clinic").hidden) return;
    console.error("Could not submit clinic guess:", error);
    $("clinic-game-error").textContent = "Couldn't check your answer. Check that the local kiosk server is running and try again.";
    $("clinic-game-error").hidden = false;
    buttons.forEach((button) => { button.disabled = false; });
    clinicSubmitting = false;
  }
}

function showClinicSummary() {
  const percentage = Math.round((clinicScore / 12) * 100);
  let message = "";
  // usage of if-else statements to determine the appropriate message based on the clinic score
  if (clinicScore === 12) {
    message = `Perfect shift! You correctly diagnosed all 12 patients. You're a Nutravet expert! 🌟`;
  } else if (clinicScore >= 10) {
    message = `Excellent work! You diagnosed ${clinicScore} out of 12 patients correctly. You're a great nurse! 💪`;
  } else if (clinicScore >= 8) {
    message = `Good job! You diagnosed ${clinicScore} out of 12 patients correctly. Keep learning! 📚`;
  } else if (clinicScore >= 5) {
    message = `You diagnosed ${clinicScore} out of 12 patients correctly. Try another shift to improve! 🚀`;
  } else {
    message = `You diagnosed ${clinicScore} out of 12 patients correctly. The Nutravet range has a lot to offer—try again to learn more! 🎓`;
  }
  $("clinic-summary-text").textContent = `${message}\n\nScore: ${clinicScore} / 12 (${percentage}%)`;
  $("clinic-summary").showModal();
  $("clinic-summary-title").focus();
}

$("start").addEventListener("click", startGame);
$("start-clinic").addEventListener("click", startClinic);
$("end").addEventListener("click", reset);
$("end-clinic").addEventListener("click", resetClinic);
$("learn").addEventListener("click", openChallenge);
$("close-challenge").addEventListener("click", () => $("challenge").close());
$("next").addEventListener("click", () => $("challenge").close());
$("close-clinic-result").addEventListener("click", () => $("clinic-result").close());
$("clinic-result-next").addEventListener("click", () => {
  $("clinic-result").close();
  if (clinicCurrent >= clinicPatients.length) {
    $("clinic").hidden = true;
    startClinicNurseAnimation();
    showClinicSummary();
  } else {
    clinicSubmitting = false;
    renderClinicPatient();
    renderClinicProducts();
    $("patient-name").focus();
  }
});
$("clinic-back-home").addEventListener("click", resetClinic);
$("challenge").addEventListener("close", () => {
  challengeGeneration++;
  if (!$("game").hidden) $("learn").focus();
});
reducedMotion.addEventListener("change", () => {
  startWelcomeAnimation();
  startClinicNurseAnimation();
  if (reducedMotion.matches) stopWandering();
});
document.addEventListener("visibilitychange", () => {
  startWelcomeAnimation();
  startClinicNurseAnimation();
  if (document.hidden) stopWandering();
});
startWelcomeAnimation();
startClinicNurseAnimation();
(() => {
  const nameEl = document.getElementById("patient-name");
  const symptomEl = document.getElementById("patient-symptom");
  if (!nameEl || !symptomEl) return;

  let activeRun = 0;

  function typeText(el, text, speed, runId) {
    return new Promise((resolve) => {
      el.textContent = "";
      el.classList.add("typing-cursor");
      let i = 0;

      function step() {
        if (runId !== activeRun) {
          el.classList.remove("typing-cursor");
          return resolve(false);
        }
        if (i < text.length) {
          el.textContent += text.charAt(i++);
          setTimeout(step, speed);
        } else {
          el.classList.remove("typing-cursor");
          resolve(true);
        }
      }
      step();
    });
  }

  function startTypewriter() {
    const nameText = nameEl.textContent.trim();
    const symptomText = symptomEl.textContent.trim();
    if (!nameText && !symptomText) return;

    const runId = ++activeRun;

    // Disconnect while typing so our own textContent updates don't re-trigger the observer
    observer.disconnect();
    nameEl.textContent = "";
    symptomEl.textContent = "";

    (async () => {
      const ok = await typeText(nameEl, nameText, 35, runId);
      if (ok) {
        await typeText(symptomEl, symptomText, 22, runId);
      }
      // Keep the blinking cursor at the end of the symptom once finished
      if (runId === activeRun && symptomText) {
        symptomEl.classList.add("typing-cursor");
      }
      observe();
    })();
  }

  const observer = new MutationObserver(() => {
    // Queue on microtask so if name and symptom are set back-to-back, both are captured
    queueMicrotask(startTypewriter);
  });

  function observe() {
    observer.observe(nameEl, { childList: true, characterData: true, subtree: true });
    observer.observe(symptomEl, { childList: true, characterData: true, subtree: true });
  }

  observe();
})();