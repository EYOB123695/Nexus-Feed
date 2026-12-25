'use client';

import { useEffect, useRef } from 'react';
import * as THREE from 'three';
import { useLiveBook } from './LiveMarket';
import { QuoteSlice, simulateSlice, sliceFromBook } from './quoteTape';

const SLICE_MS = 180;
const LANES = 4;
const LANE_X = [-2.5, -1.25, 1.25, 2.5];
const LANE_COLORS = ['#10b981', '#6ee7b7', '#fda4af', '#f43f5e'];
const SIMULATED_COLOR = '#475569';
const SLICE_GAP = 0.62;

/**
 * A 3D tape of the best bids (green) and asks (red). The nearest row is now and older rows
 * recede. Bar height is the size quoted, and the whole tape bends as the price moves.
 * Simulated rows are grey, so live rows visibly push them away once the feed connects.
 */
export default function MarketScene() {
  const mountRef = useRef<HTMLDivElement>(null);
  const book = useLiveBook();
  const bookRef = useRef(book);

  useEffect(() => {
    bookRef.current = book;
  }, [book]);

  useEffect(() => {
    const mount = mountRef.current;
    if (!mount) return;

    const isSmall = window.matchMedia('(max-width: 767px)').matches;
    const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const sliceCount = isSmall ? 48 : 84;

    let renderer: THREE.WebGLRenderer;
    try {
      renderer = new THREE.WebGLRenderer({ antialias: !isSmall, alpha: true });
    } catch {
      return; // No WebGL: the page background is enough on its own.
    }
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, isSmall ? 1.25 : 1.75));
    mount.appendChild(renderer.domElement);

    const scene = new THREE.Scene();
    scene.fog = new THREE.Fog('#080B10', 12, sliceCount * SLICE_GAP * 0.92);
    const camera = new THREE.PerspectiveCamera(46, 1, 0.1, 120);

    scene.add(new THREE.AmbientLight('#8fa3c0', 1.1));
    const keyLight = new THREE.DirectionalLight('#ffffff', 2.4);
    keyLight.position.set(-5, 9, 6);
    scene.add(keyLight);

    const geometry = new THREE.BoxGeometry(1, 1, 1);
    geometry.translate(0, 0.5, 0);
    const material = new THREE.MeshStandardMaterial({ roughness: 0.42, metalness: 0.15 });
    const bars = new THREE.InstancedMesh(geometry, material, sliceCount * LANES);
    bars.frustumCulled = false;
    scene.add(bars);

    const grid = new THREE.GridHelper(140, 112, '#1b2433', '#131a26');
    grid.position.y = -0.01;
    scene.add(grid);

    // Newest slice first.
    let tape: QuoteSlice[] = [];
    for (let i = 0; i < sliceCount; i++) tape.unshift(simulateSlice(tape[0]));
    let center = tape[0].mid;

    const laneColors = LANE_COLORS.map((hex) => new THREE.Color(hex));
    const simulatedColor = new THREE.Color(SIMULATED_COLOR);
    const paint = () => {
      tape.forEach((slice, s) => {
        laneColors.forEach((laneColor, lane) => {
          bars.setColorAt(s * LANES + lane, slice.simulated ? simulatedColor : laneColor);
        });
      });
      if (bars.instanceColor) bars.instanceColor.needsUpdate = true;
    };
    paint();

    const pushSlice = () => {
      const live = bookRef.current;
      const next = live ? sliceFromBook(live) : simulateSlice(tape[0]);
      if (next.simulated !== tape[0].simulated) {
        // Line up the older rows with the new price so the tape does not jump.
        const shift = next.mid - tape[0].mid;
        tape = tape.map((slice) => ({ ...slice, mid: slice.mid + shift }));
        center += shift;
      }
      tape.unshift(next);
      tape.length = sliceCount;
      paint();
    };

    const matrix = new THREE.Matrix4();
    const draw = (progress: number, time: number) => {
      center += (tape[0].mid - center) * 0.04;
      // 1 basis point of price movement bends the tape by 1.3 units.
      const bend = 13000 / center;
      for (let s = 0; s < sliceCount; s++) {
        const slice = tape[s];
        const x = THREE.MathUtils.clamp((slice.mid - center) * bend, -7, 7);
        const z = -(s + progress) * SLICE_GAP;
        const grow = s === 0 ? progress : 1;
        for (let lane = 0; lane < LANES; lane++) {
          const height = Math.log1p(slice.sizes[lane] * 4) * 0.78 * grow;
          matrix.makeScale(0.96, Math.max(height, 0.0001), 0.4);
          matrix.setPosition(LANE_X[lane] + x, 0, z);
          bars.setMatrixAt(s * LANES + lane, matrix);
        }
      }
      bars.instanceMatrix.needsUpdate = true;

      const sway = reduceMotion ? 0 : Math.sin(time / 9000) * 0.9;
      camera.position.set((isSmall ? 3.4 : 5.2) + sway, isSmall ? 6.4 : 5, 6.2);
      camera.lookAt(isSmall ? 0 : -6, isSmall ? -5.5 : 0.6, -11);
      renderer.render(scene, camera);
    };

    const resize = () => {
      const { clientWidth, clientHeight } = mount;
      if (!clientWidth || !clientHeight) return;
      renderer.setSize(clientWidth, clientHeight);
      camera.aspect = clientWidth / clientHeight;
      camera.updateProjectionMatrix();
      draw(1, 0);
    };
    const resizeObserver = new ResizeObserver(resize);
    resizeObserver.observe(mount);

    let frame = 0;
    let lastSlice = performance.now();
    const loop = (now: number) => {
      if (now - lastSlice >= SLICE_MS) {
        pushSlice();
        // After a pause, continue from now instead of catching up.
        lastSlice = now - lastSlice > SLICE_MS * 4 ? now : lastSlice + SLICE_MS;
      }
      draw(Math.min(1, (now - lastSlice) / SLICE_MS), now);
      frame = requestAnimationFrame(loop);
    };

    // Only animate while the scene is on screen, and never for people who prefer less motion.
    const visibility = new IntersectionObserver(([entry]) => {
      cancelAnimationFrame(frame);
      if (entry.isIntersecting && !reduceMotion) frame = requestAnimationFrame(loop);
    });
    visibility.observe(mount);

    return () => {
      cancelAnimationFrame(frame);
      visibility.disconnect();
      resizeObserver.disconnect();
      geometry.dispose();
      material.dispose();
      bars.dispose();
      grid.dispose();
      renderer.dispose();
      renderer.domElement.remove();
    };
  }, []);

  return <div ref={mountRef} className="absolute inset-0" aria-hidden="true" />;
}
