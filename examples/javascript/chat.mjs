// Send a normal and a streaming request through Baton with the OpenAI JS SDK.
//
//   npm install
//   BATON_URL=http://127.0.0.1:8080/v1 BATON_TOKEN=dev-token node chat.mjs
import OpenAI from "openai";

const client = new OpenAI({
  baseURL: process.env.BATON_URL ?? "http://127.0.0.1:8080/v1",
  apiKey: process.env.BATON_TOKEN, // Baton's client token
});
const model = process.env.BATON_MODEL ?? "qwen2.5-0.5b-instruct";

const reply = await client.chat.completions.create({
  model,
  messages: [{ role: "user", content: "Say hello in five words." }],
});
console.log("non-streaming:", reply.choices[0].message.content);

process.stdout.write("streaming:     ");
const stream = await client.chat.completions.create({
  model,
  messages: [{ role: "user", content: "Say hello in five words." }],
  stream: true,
});
for await (const chunk of stream) {
  process.stdout.write(chunk.choices[0]?.delta?.content ?? "");
}
process.stdout.write("\n");
