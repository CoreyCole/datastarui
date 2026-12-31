// DatastarUI Virtual Joystick controller — vanilla ESM, zero dependencies.
// Customize freely after copying into ui/dsui/joystick/joystick.js.
//
// Emits bubbling CustomEvents on each [data-dsui="joystick"] element:
//   dsui:joystick:start | dsui:joystick:move | dsui:joystick:end
//   detail: { name, x, y, magnitude, angle, active, pointerId }

if (!globalThis.__dsuiJoystickInit) {
  globalThis.__dsuiJoystickInit = true;

  const states = new WeakMap();
  const activePointers = new Map(); // pointerId -> element (O(1) lookup, no DOM scan when idle)

  function getState(el) {
    let s = states.get(el);
    if (!s) {
      s = {
        pointerId: null,
        raf: 0,
        timer: 0,
        dirty: false,
        lastEmit: 0,
        keys: new Set(),
        cur: { x: 0, y: 0, magnitude: 0, angle: 0, active: false },
      };
      states.set(el, s);
    }
    return s;
  }

  function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
  }

  function round4(v) {
    const r = Math.round(v * 10000) / 10000;
    return Object.is(r, -0) ? 0 : r;
  }

  function emit(el, type, cur, pointerId) {
    el.dispatchEvent(
      new CustomEvent(`dsui:joystick:${type}`, {
        bubbles: true,
        composed: true,
        detail: {
          name: el.dataset.dsuiNs || "_joystick",
          ...cur,
          pointerId,
        },
      })
    );
  }

  function applyVisual(el, dx, dy, active) {
    el.style.setProperty("--joy-dx", `${dx.toFixed(1)}px`);
    el.style.setProperty("--joy-dy", `${dy.toFixed(1)}px`);
    el.dataset.active = active ? "true" : "false";
  }

  function knobSize(el) {
    const k = el.querySelector(".dsui-joy-knob");
    if (k) {
      const w = k.getBoundingClientRect().width;
      if (w > 0) return w;
    }
    return el.getBoundingClientRect().width * 0.44;
  }

  function compute(el, clientX, clientY) {
    const rect = el.getBoundingClientRect();
    const radius = Math.max(1, (Math.min(rect.width, rect.height) - knobSize(el)) / 2);
    const axis = el.dataset.dsuiAxis || "both";
    let dx = axis === "y" ? 0 : clientX - (rect.left + rect.width / 2);
    let dy = axis === "x" ? 0 : clientY - (rect.top + rect.height / 2);
    const dist = Math.hypot(dx, dy);
    const ux = dist > 0 ? dx / dist : 0;
    const uyRaw = dist > 0 ? dy / dist : 0;
    if (dist > radius) {
      dx = ux * radius;
      dy = uyRaw * radius;
    }
    const rawMag = clamp(dist / radius, 0, 1);
    const parsedDz = Number(el.dataset.dsuiDeadzone);
    const dz = Number.isFinite(parsedDz) ? clamp(parsedDz, 0, 0.49) : 0.12;
    const invertY = el.dataset.dsuiInvertY === "true";

    let x = 0;
    let y = 0;
    let magnitude = 0;
    let angle = 0;
    if (rawMag > dz) {
      magnitude = (rawMag - dz) / (1 - dz);
      const uy = invertY ? uyRaw : -uyRaw;
      x = clamp(ux * magnitude, -1, 1);
      y = clamp(uy * magnitude, -1, 1);
      angle = Math.atan2(y, x);
    }
    return {
      dx,
      dy,
      x: round4(x),
      y: round4(y),
      magnitude: round4(magnitude),
      angle: round4(angle),
    };
  }

  function cancelPending(s) {
    if (s.raf) {
      cancelAnimationFrame(s.raf);
      s.raf = 0;
    }
    if (s.timer) {
      clearTimeout(s.timer);
      s.timer = 0;
    }
    s.dirty = false;
  }

  function scheduleRafFlush(el) {
    const s = getState(el);
    if (s.raf) return;
    s.raf = requestAnimationFrame(() => {
      s.raf = 0;
      if (!s.dirty || s.pointerId === null) return;
      s.dirty = false;
      s.lastEmit = performance.now();
      emit(el, "move", s.cur, s.pointerId);
    });
  }

  function updateFromPointer(el, ev, type) {
    const s = getState(el);
    const r = compute(el, ev.clientX, ev.clientY);
    applyVisual(el, r.dx, r.dy, true);
    const next = { x: r.x, y: r.y, magnitude: r.magnitude, angle: r.angle, active: true };
    s.cur = next;

    if (type === "start") {
      cancelPending(s);
      s.lastEmit = performance.now();
      emit(el, "start", next, ev.pointerId);
      return;
    }

    s.dirty = true;
    if (s.raf || s.timer) return; // already scheduled; will flush latest s.cur

    const throttleMs = Math.max(0, Number(el.dataset.dsuiThrottle) || 0);
    if (throttleMs > 0) {
      const elapsed = performance.now() - s.lastEmit;
      const remaining = throttleMs - elapsed;
      if (remaining > 0) {
        s.timer = setTimeout(() => {
          s.timer = 0;
          if (!s.dirty || s.pointerId === null) return;
          scheduleRafFlush(el);
        }, remaining);
        return;
      }
    }
    scheduleRafFlush(el);
  }

  function release(el, pointerId) {
    const s = getState(el);
    cancelPending(s);
    if (pointerId !== -1) {
      activePointers.delete(pointerId);
      try {
        if (el.hasPointerCapture && el.hasPointerCapture(pointerId)) {
          el.releasePointerCapture(pointerId);
        }
      } catch {}
    }
    s.pointerId = null;

    const shouldReturn = el.dataset.dsuiReturn !== "false";
    if (shouldReturn) {
      applyVisual(el, 0, 0, false);
      s.cur = { x: 0, y: 0, magnitude: 0, angle: 0, active: false };
    } else {
      el.dataset.active = "false";
      s.cur = { ...s.cur, active: false };
    }
    emit(el, "end", s.cur, pointerId);
  }

  document.addEventListener("pointerdown", (ev) => {
    const el = ev.target && ev.target.closest && ev.target.closest('[data-dsui="joystick"]');
    if (!el) return;
    const s = getState(el);
    if (s.pointerId !== null) return; // already captured by another finger
    ev.preventDefault();
    s.pointerId = ev.pointerId;
    activePointers.set(ev.pointerId, el);
    try {
      el.setPointerCapture(ev.pointerId);
    } catch {}
    updateFromPointer(el, ev, "start");
  });

  document.addEventListener("pointermove", (ev) => {
    const el = activePointers.get(ev.pointerId);
    if (!el) return;
    const s = getState(el);
    if (s.pointerId !== ev.pointerId) return;
    ev.preventDefault();
    updateFromPointer(el, ev, "move");
  });

  for (const evtName of ["pointerup", "pointercancel", "lostpointercapture"]) {
    document.addEventListener(evtName, (ev) => {
      const el = activePointers.get(ev.pointerId);
      if (!el) return;
      const s = getState(el);
      if (s.pointerId !== ev.pointerId) return;
      release(el, ev.pointerId);
    });
  }

  // Keyboard fallback when focused (Arrow keys + WASD; Escape resets).
  const keyMap = {
    ArrowLeft: [-1, 0],
    KeyA: [-1, 0],
    ArrowRight: [1, 0],
    KeyD: [1, 0],
    ArrowUp: [0, 1],
    KeyW: [0, 1],
    ArrowDown: [0, -1],
    KeyS: [0, -1],
  };

  function keyAllowedForAxis(code, axis) {
    const v = keyMap[code];
    if (!v) return false;
    if (axis === "x") return v[0] !== 0;
    if (axis === "y") return v[1] !== 0;
    return true;
  }

  function syncKeyboard(el, type) {
    const s = getState(el);
    const axis = el.dataset.dsuiAxis || "both";
    let kx = 0;
    let ky = 0;
    for (const code of s.keys) {
      if (!keyAllowedForAxis(code, axis)) continue;
      const v = keyMap[code];
      kx += v[0];
      ky += v[1];
    }
    const rawLen = Math.hypot(kx, ky);
    const mag = rawLen > 0 ? 1 : 0;
    const x = rawLen > 0 ? kx / rawLen : 0;
    const y = rawLen > 0 ? ky / rawLen : 0;
    const rect = el.getBoundingClientRect();
    const radius = Math.max(1, (Math.min(rect.width, rect.height) - knobSize(el)) / 2);
    const invertY = el.dataset.dsuiInvertY === "true";
    applyVisual(el, x * radius, (invertY ? y : -y) * radius, mag > 0);
    s.cur = {
      x: round4(x),
      y: round4(y),
      magnitude: round4(mag),
      angle: mag > 0 ? round4(Math.atan2(y, x)) : 0,
      active: mag > 0,
    };
    emit(el, type, s.cur, -1);
  }

  document.addEventListener("keydown", (ev) => {
    const el = ev.target && ev.target.closest && ev.target.closest('[data-dsui="joystick"]');
    if (!el || el.dataset.dsuiKeyboard === "false") return;
    if (ev.code === "Escape") {
      const s = getState(el);
      if (s.keys.size > 0 || s.cur.active) {
        s.keys.clear();
        release(el, -1);
      }
      return;
    }
    const axis = el.dataset.dsuiAxis || "both";
    if (!keyAllowedForAxis(ev.code, axis)) return;
    ev.preventDefault();
    const s = getState(el);
    if (s.keys.has(ev.code)) return; // ignore key repeat
    const wasEmpty = s.keys.size === 0;
    s.keys.add(ev.code);
    syncKeyboard(el, wasEmpty ? "start" : "move");
  });

  document.addEventListener("keyup", (ev) => {
    const el = ev.target && ev.target.closest && ev.target.closest('[data-dsui="joystick"]');
    if (!el || !keyMap[ev.code]) return;
    const s = getState(el);
    if (!s.keys.delete(ev.code)) return;
    syncKeyboard(el, s.keys.size === 0 ? "end" : "move");
  });

  document.addEventListener("focusout", (ev) => {
    const el = ev.target && ev.target.closest && ev.target.closest('[data-dsui="joystick"]');
    if (!el) return;
    const s = getState(el);
    if (s.keys.size > 0) {
      s.keys.clear();
      release(el, -1);
    }
  });
}
