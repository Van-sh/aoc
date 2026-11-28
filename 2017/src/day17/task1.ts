import path from "node:path";

const PATH = path.join("inputs", "day17", "input.txt");
const TOTAL = 2017;

async function task1() {
   let stepSize = +(await Bun.file(PATH).text()).trim();

   let pos = 0;
   const buff = [] as number[];
   for (let i = 0; i <= TOTAL; i++) {
      buff.splice(pos, 0, i);

      if (i !== TOTAL) {
         pos = ((pos + stepSize) % buff.length) + 1;
      }
   }

   console.log(buff[pos + 1]);
}

console.time("Task Done");
await task1();
console.timeEnd("Task Done");
