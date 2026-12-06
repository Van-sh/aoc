import path from "node:path";

const PATH = path.join("inputs", "day20", "input.txt");

async function task1() {
   const particles = (await Bun.file(PATH).text())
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

   const t = 1_000; // Arbitrary long term value
   let minDistance = Number.MAX_SAFE_INTEGER;
   let result = -1;
   for (let i = 0; i < particles.length; i++) {
      const particle = particles[i]!;

      particle.sx += (particle.vx + (1 / 2) * particle.ax * t) * t;
      particle.sy += (particle.vy + (1 / 2) * particle.ay * t) * t;
      particle.sz += (particle.vz + (1 / 2) * particle.az * t) * t;

      const distance = Math.abs(particle.sx) + Math.abs(particle.sy) + Math.abs(particle.sz);
      if (distance < minDistance) {
         result = i;
         minDistance = distance;
      }
   }

   console.log(result);
}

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
await task1();
console.timeEnd("Task Done");
