-- The columns of opencode's session_message and session_part tables (fork build v2.6.4) that
-- staged_session.py reads, with the rows of one probe turn: write, write, read, shell, answer.
-- Reasoning text trimmed.
CREATE TABLE session_message (
  id text PRIMARY KEY,
  session_id text NOT NULL,
  type text NOT NULL,
  seq integer NOT NULL,
  time_created integer NOT NULL,
  time_updated integer NOT NULL,
  data text NOT NULL
);
CREATE TABLE session_part (
  message_id text NOT NULL,
  session_id text NOT NULL,
  ordinal integer NOT NULL,
  type text NOT NULL,
  call_id text,
  time_created integer NOT NULL,
  time_updated integer NOT NULL,
  data text NOT NULL,
  PRIMARY KEY (message_id, ordinal)
);
INSERT INTO session_message VALUES
('msg_28db47cc6001IFSDQa6qBwRfkF','ses_d724b836fffe8JgqS5hKkzk0AW','user',5,1797673745859,1797673745859,'{"time":{"created":1797673745859},"text":"Create two small files: notes/a.txt containing the word alpha, and notes/b.txt containing the word beta. Then read notes/a.txt back with your read tool, and finally move the notes directory to ../retired/notes-probe/ using a shell command. Keep your reply to one sentence."}'),
('msg_28db47dd3001tF2ERla4PxvHXR','ses_d724b836fffe8JgqS5hKkzk0AW','assistant',6,1797673745899,1797673764198,'{"agent":"build","finish":"tool-calls"}'),
('msg_28db4c56c001ODQ7zIBNzJmXWk','ses_d724b836fffe8JgqS5hKkzk0AW','assistant',18,1797673765414,1797673768511,'{"agent":"build","finish":"tool-calls"}'),
('msg_28db4d645001gJqOWDBXLU5MjS','ses_d724b836fffe8JgqS5hKkzk0AW','assistant',28,1797673769677,1797673772521,'{"agent":"build","finish":"tool-calls"}'),
('msg_28db4e5ef001fwVxRwdfGXKTnW','ses_d724b836fffe8JgqS5hKkzk0AW','assistant',38,1797673773802,1797673776056,'{"agent":"build","finish":"tool-calls"}'),
('msg_28db4f3bc001AwuAFYtdv0ncBc','ses_d724b836fffe8JgqS5hKkzk0AW','assistant',48,1797673777260,1797673779075,'{"agent":"build","finish":"stop"}'),
('msg_28db4ff870013m1fUUznAQcQJY','ses_d724b836fffe8JgqS5hKkzk0AW','idle',56,1797673779079,1797673779079,'{"time":{"created":1797673779079},"outcome":"succeeded"}');
INSERT INTO session_part VALUES
('msg_28db47dd3001tF2ERla4PxvHXR','ses_d724b836fffe8JgqS5hKkzk0AW',0,'reasoning',NULL,1797673763030,1797673764140,'{"type":"reasoning","text":"Let me do the tasks."}'),
('msg_28db47dd3001tF2ERla4PxvHXR','ses_d724b836fffe8JgqS5hKkzk0AW',1,'text',NULL,1797673763030,1797673764140,'{"type":"text","text":"*topic: *new-topic* [file-creation, notes-probe, read-back, move-dir]*\n\n"}'),
('msg_28db47dd3001tF2ERla4PxvHXR','ses_d724b836fffe8JgqS5hKkzk0AW',2,'tool','call_f30da273516a34b869e707a0c9099170_0',1797673764133,1797673764151,'{"type":"tool","id":"call_f30da273516a34b869e707a0c9099170_0","name":"write","executed":false,"state":{"status":"completed","input":{"path":"notes/a.txt","content":"alpha\n"},"content":[{"type":"text","text":"Created file successfully: notes/a.txt"}],"metadata":{"truncated":false}}}'),
('msg_28db4c56c001ODQ7zIBNzJmXWk','ses_d724b836fffe8JgqS5hKkzk0AW',0,'reasoning',NULL,1797673768176,1797673768458,'{"type":"reasoning","text":"Now create b.txt.\n"}'),
('msg_28db4c56c001ODQ7zIBNzJmXWk','ses_d724b836fffe8JgqS5hKkzk0AW',1,'tool','call_78e6c3dd785f09c5f535822dd981e821_0',1797673768453,1797673768464,'{"type":"tool","id":"call_78e6c3dd785f09c5f535822dd981e821_0","name":"write","executed":false,"state":{"status":"completed","input":{"path":"notes/b.txt","content":"beta\n"},"content":[{"type":"text","text":"Created file successfully: notes/b.txt"}],"metadata":{"truncated":false}}}'),
('msg_28db4d645001gJqOWDBXLU5MjS','ses_d724b836fffe8JgqS5hKkzk0AW',0,'reasoning',NULL,1797673771026,1797673772494,'{"type":"reasoning","text":"Read first, then move.\n"}'),
('msg_28db4d645001gJqOWDBXLU5MjS','ses_d724b836fffe8JgqS5hKkzk0AW',1,'tool','call_e749712ef343b12dfefddd8367ef6194_0',1797673772487,1797673772509,'{"type":"tool","id":"call_e749712ef343b12dfefddd8367ef6194_0","name":"read","executed":false,"state":{"status":"completed","input":{"path":"notes/a.txt"},"content":[{"type":"text","text":"Read file notes/a.txt, lines 1-1\n1: alpha"}],"metadata":{"truncated":false}}}'),
('msg_28db4e5ef001fwVxRwdfGXKTnW','ses_d724b836fffe8JgqS5hKkzk0AW',0,'reasoning',NULL,1797673775178,1797673775478,'{"type":"reasoning","text":"Now move the directory.\n"}'),
('msg_28db4e5ef001fwVxRwdfGXKTnW','ses_d724b836fffe8JgqS5hKkzk0AW',1,'tool','call_7ecb8e9501fc342e506347bcfbbadb47_0',1797673775475,1797673776022,'{"type":"tool","id":"call_7ecb8e9501fc342e506347bcfbbadb47_0","name":"shell","executed":false,"state":{"status":"completed","input":{"command":"mv notes ../retired/notes-probe/"},"content":[{"type":"text","text":"(no output, exit code 0)"}],"metadata":{"status":"completed","truncated":false,"exit":0}}}'),
('msg_28db4f3bc001AwuAFYtdv0ncBc','ses_d724b836fffe8JgqS5hKkzk0AW',0,'reasoning',NULL,1797673778609,1797673779057,'{"type":"reasoning","text":"Done. One sentence reply.\n"}'),
('msg_28db4f3bc001AwuAFYtdv0ncBc','ses_d724b836fffe8JgqS5hKkzk0AW',1,'text',NULL,1797673778609,1797673779057,'{"type":"text","text":"Created `notes/a.txt` (alpha) and `notes/b.txt` (beta), confirmed `notes/a.txt` reads back as `alpha`, and moved the directory to `../retired/notes-probe/`."}');
