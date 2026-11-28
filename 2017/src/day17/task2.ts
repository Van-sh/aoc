import path from "node:path";

const PATH = path.join("inputs", "day17", "input.txt");
const TOTAL = 50_000_000;

async function task2() {
   let stepSize = +(await Bun.file(PATH).text()).trim();

   let zeroPos = 0;
   let insertPos = 1;
   let buffSize = 1;

   let result = -1;
   for (let i = 1; i <= TOTAL; i++) {
      if (insertPos === zeroPos + 1) {
         result = i;
      }
      if (insertPos < zeroPos) {
         zeroPos += 1;
      }
      buffSize += 1;

      insertPos = ((insertPos + stepSize) % buffSize) + 1;
   }

   console.log(result);
}

console.time("Task Done");
await task2();
console.timeEnd("Task Done");
