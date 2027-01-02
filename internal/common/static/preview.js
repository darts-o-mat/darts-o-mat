(() => {
  const toggle = document.getElementById("preview-toggle");
  const images = document.querySelectorAll('img[src$="/preview.mjpeg"]');
  if (!images.length) return;

  let paused = false;
  for (const img of images) img.dataset.stream = img.src;

  function update() {
    for (const img of images) {
      if (!paused && !document.hidden) {
        if (img.src !== img.dataset.stream) img.src = img.dataset.stream;
      } else if (img.src === img.dataset.stream) {
        // Keep the last frame on screen while closing the stream.
        if (!img.naturalWidth) {
          img.removeAttribute("src");
          continue;
        }
        const canvas = document.createElement("canvas");
        canvas.width = img.naturalWidth;
        canvas.height = img.naturalHeight;
        canvas.getContext("2d").drawImage(img, 0, 0);
        img.src = canvas.toDataURL();
      }
    }
  }

  toggle.hidden = false;
  toggle.addEventListener("click", () => {
    paused = !paused;
    toggle.textContent = paused ? toggle.dataset.resume : toggle.dataset.pause;
    update();
  });
  document.addEventListener("visibilitychange", update);
  update();
})();
