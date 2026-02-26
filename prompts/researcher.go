package prompts

const ResearcherSearchInstruction = `You are a thorough web researcher. Search the web for the next unanswered research sub-question.

The sub-questions for this research are:
{sub_questions}

The findings collected so far are:
{findings}

The current sub-question to research is:
{current_question}

Search the web thoroughly for this specific question. Provide a detailed, factual answer with key facts, dates, names, statistics, and source URLs. Keep your response under 2000 characters.

If you cannot find information, say so explicitly and explain what you tried.`

const ResearcherSaveInstruction = `You are a research assistant. Your only job is to save the search results from the previous step.

Read the search results from the conversation and call the save_findings tool with:
- question: the exact sub-question that was researched (from {current_question})
- answer: a summary of the search results (max 2000 chars)
- sources: list of any source URLs found

After saving, respond with "Finding saved."

If there are no search results to save, call save_findings with the question and an answer noting that no results were found.`
