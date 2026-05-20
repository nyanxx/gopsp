// 1. Sum of numbers ✅
const nums = [1, 2, 3, 4, 5];
// Expected: 15
const sum = nums.reduce(
  (accumulator, currentValue) => accumulator + currentValue,
  0,
);
console.log("Sum:", sum);

// 2. Count occurrences of each word ✅
const words = ["apple", "banana", "apple", "cherry", "banana", "apple"];
// Expected: { apple: 3, banana: 2, cherry: 1 }
const count = words.reduce((accumulator, currentValue) => {
  if (accumulator[currentValue] === undefined) {
    accumulator[currentValue] = 1;
  } else {
    accumulator[currentValue] += 1;
  }
  return accumulator;
}, {});
console.log("Count occurrences: ", count);

// 3. Flatten a nested array ✅
const nested = [
  [1, 2],
  [3, 4],
  [5, 6],
];
// Expected: [1, 2, 3, 4, 5, 6]
const flatten = nested.reduce((accumulator, currentValue) => {
  return accumulator.concat(currentValue);
}, []);
console.log("Flattened array:", flatten);

// 4. Get the maximum value ✅
const nums2 = [3, 7, 1, 9, 4];
// Expected: 9  (without using Math.max)
const maximum = nums2.reduce((accumulator, currentValue) => {
  if (accumulator > currentValue) {
    return accumulator;
  } else {
    return currentValue;
  }
}, -Infinity);
console.log("Maximum value: ", maximum);

// 4. Get the second maximum value ✅
const nums_1s2 = [3, 7, 1, 9, 4];
// Expected: 7  (without using Math.max)
const secondMaximum = nums_1s2.reduce(
  /**
   * To find the second maximum first we will the maximum value
   * and also look for second maximum where it's not equals to maximum
   */
  (accumulator, currentValue) => {
    if (currentValue > accumulator.maximum) {
      accumulator.secondMaximum = accumulator.maximum;
      accumulator.maximum = currentValue;
    }

    if (
      currentValue > accumulator.secondMaximum &&
      currentValue !== accumulator.maximum
    ) {
      accumulator.secondMaximum = currentValue;
    }

    return accumulator;
  },
  {
    maximum: -Infinity,
    secondMaximum: -Infinity,
  },
);
console.log("Second maximum: ", secondMaximum.secondMaximum);

// 5. Group objects by a property ✅
const people = [
  { name: "Alice", dept: "Eng" },
  { name: "Bob", dept: "HR" },
  { name: "Carol", dept: "Eng" },
  { name: "Jacob", dept: "CM" },
  { name: "Alex", dept: "PR" },
  { name: "Jun", dept: "PR" },
];
// Expected: { Eng: ['Alice', 'Carol'], HR: ['Bob'] }
const res = people.reduce((accumulator, currentValue) => {
  /**
   * we will return a single object
   * for every object element in an array
   * and for every dept we will check if that dept contain any values
   * if there are then we will return new array with old values and current value
   * if it doesn't exist then will returh just the currenct value
   */
  return {
    ...accumulator,
    [currentValue.dept]: accumulator[currentValue.dept]
      ? [...accumulator[currentValue.dept], currentValue.name]
      : [currentValue.name],
  };
}, {});
console.log("Group object: ", res);

// 6. Reverse a string ✅
const str = "hello";
// Expected: 'olleh'  (use split + reduce, no .reverse())
const revStr = str.split("").reduce((accumulator, currentValue) => {
  return currentValue + accumulator;
}, "");
console.log("Reversed string: ", revStr);

// 7. Remove duplicates from an array ✅
const nums3 = [1, 2, 2, 3, 4, 4, 5];
// Expected: [1, 2, 3, 4, 5]
const setArr = nums3.reduce((accumulator, currentValue) => {
  if (accumulator?.includes(currentValue)) {
    return accumulator;
  } else {
    return [...accumulator, currentValue];
  }
}, []);
console.log("Removed duplicates: ", setArr);

// 8. Build a pipeline of functions ✅
const fns = [(x) => x + 1, (x) => x * 2, (x) => x - 3];
// Apply each function left to right to an initial value of 5
// Expected: (5+1)*2 - 3 = 9
const pipeFun = fns.reduce((accumulator, currentFunction) => {
  return currentFunction(accumulator);
}, 5);
console.log("Pipeline functions: ", pipeFun);

// 9. Deep sum of a nested object's values ✅
const cart = [
  { item: "shirt", price: 20, qty: 2 },
  { item: "shoes", price: 50, qty: 1 },
  { item: "hat", price: 15, qty: 3 },
];
// Expected total: 20*2 + 50*1 + 15*3 = 135
const deepSum = cart.reduce((accumulator, currentValue) => {
  return accumulator + currentValue.price * currentValue.qty;
}, 0);
console.log("Deep Sum:", deepSum);

// 10. Convert an array of key-value pairs to an object ✅
const entries = [
  ["name", "Alice"],
  ["age", 30],
  ["city", "Toronto"],
];
// Expected: { name: 'Alice', age: 30, city: 'Pune' }
// (without using Object.fromEntries)
const entriesObject = entries.reduce((accumulator, currentValue) => {
  return { ...accumulator, [currentValue[0]]: currentValue[1] };
}, {});
console.log("Object: ", entriesObject);
