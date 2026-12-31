# Prints a usage report for the sum command.
def report(path)
  File.readlines(path).each { |line| puts line.strip }
end

report(ARGV[0])
