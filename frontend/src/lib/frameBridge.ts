// Script que corre dentro del iframe del correo y avisa al padre por
// postMessage: los clics en enlaces y la altura del documento.
//
// Por qué existe: en WebKitGTK (Linux) los listeners que el padre registra en
// un iframe sandbox sin allow-scripts no se ejecutan, así que el padre no
// puede atender los clics desde afuera. El iframe tiene origen opaco
// (sandbox="allow-scripts", sin allow-same-origin) y este es el único script
// que la CSP deja correr, por su hash.
//
// La altura se avisa al cargar el documento y cada imagen, y en cada cambio
// de tamaño. El ResizeObserver solo no alcanza: espera a que se pinte un cuadro.
//
// Usa solo los globales document, parent y ResizeObserver.
// Al cambiar el texto, actualizar FRAME_SCRIPT_HASH (lo verifica un test).
export const FRAME_SCRIPT = `(function () {
  var post = function (m) { parent.postMessage(m, "*"); };
  var open = function (ev) {
    var t = ev.target;
    var a = t && t.closest ? t.closest("a") : null;
    if (!a || a.namespaceURI !== "http://www.w3.org/1999/xhtml") return;
    var href = a.href;
    if (typeof href !== "string" || href === "") return;
    ev.preventDefault();
    post({ kind: "link", href: href });
  };
  document.addEventListener("click", open);
  document.addEventListener("auxclick", function (ev) { if (ev.button === 1) open(ev); });
  var root = document.documentElement;
  var size = function () {
    post({ kind: "height", height: Math.ceil(root.getBoundingClientRect().height) });
  };
  document.addEventListener("DOMContentLoaded", size);
  document.addEventListener("load", size, true);
  new ResizeObserver(size).observe(root);
})();`;

export const FRAME_SCRIPT_HASH = "sha256-VVQY8yhyJed6f+LJoEkulm7CBhha9sEAqFY+Yj7B7l0=";
