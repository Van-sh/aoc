import path from "node:path";

const PATH = path.join("inputs", "day20", "input.txt");

async function task2() {
   let particles = (await Bun.file(PATH).text())
      .trim()
      .split("\n")
      .map((line) => {
         const numbers = line
            .replaceAll(/(.=<)|(\s)|(>)/g, "")
            .split(",")
            .map(Number);

         return {
            sx: numbers[0],
            sy: numbers[1],
            sz: numbers[2],
            vx: numbers[3],
            vy: numbers[4],
            vz: numbers[5],
            ax: numbers[6],
            ay: numbers[7],
            az: numbers[8],
         } as Particle;
      });

   for (let t = 1; t <= 1_000; t++) {
      const positions = new Map<MapKey, number>();
      for (let i = 0; i < particles.length; i++) {
         const particle = particles[i]!;

         particle.vx += particle.ax;
         particle.vy += particle.ay;
         particle.vz += particle.az;

         particle.sx += particle.vx;
         particle.sy += particle.vy;
         particle.sz += particle.vz;

         const position = particleToMapKey(particle);
         positions.set(position, positions.getOrInsert(position, 0) + 1);
      }

      const collisions = Array.from(
         positions
            .entries()
            .filter((pos) => pos[1] > 1)
            .map((pos) => pos[0]),
      );

      particles = particles.filter(
         (particle) => !collisions.some((pos) => pos === particleToMapKey(particle)),
      );
   }

   const result = particles.length;

   console.log(result);
}

function particleToMapKey(particle: Particle) {
   return `(${particle.sx},${particle.sy},${particle.sz})` as const;
}

type MapKey = `(${number},${number},${number})`;

type Particle = {
   sx: number;
   sy: number;
   sz: number;
   vx: number;
   vy: number;
   vz: number;
   ax: number;
   ay: number;
   az: number;
};

console.time("Task Done");
await task2();
console.timeEnd("Task Done");
