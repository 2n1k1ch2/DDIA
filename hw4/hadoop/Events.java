import java.io.IOException;
import java.math.BigDecimal;
import org.apache.hadoop.conf.Configuration;
import org.apache.hadoop.fs.Path;
import org.apache.hadoop.io.LongWritable;
import org.apache.hadoop.io.Text;
import org.apache.hadoop.mapreduce.Job;
import org.apache.hadoop.mapreduce.Mapper;
import org.apache.hadoop.mapreduce.Reducer;
import org.apache.hadoop.mapreduce.lib.input.FileInputFormat;
import org.apache.hadoop.mapreduce.lib.output.FileOutputFormat;

public class Events {
  enum Counters { MALFORMED }
  public static class Map extends Mapper<LongWritable, Text, Text, Text> {
    public void map(LongWritable key, Text line, Context ctx) throws IOException, InterruptedException {
      String[] p = line.toString().split(",", -1);
      try {
        if (p.length != 5 || p[0].isEmpty() || p[1].isEmpty() || p[2].isEmpty() || p[3].isEmpty()) throw new IllegalArgumentException();
        long cents = new BigDecimal(p[4]).movePointRight(2).longValueExact();
        ctx.write(new Text(p[2]), new Text("1," + cents));
      } catch (IllegalArgumentException | ArithmeticException e) { ctx.getCounter(Counters.MALFORMED).increment(1); }
    }
  }
  public static class Sum extends Reducer<Text, Text, Text, Text> {
    public void reduce(Text key, Iterable<Text> values, Context ctx) throws IOException, InterruptedException {
      long count = 0, cents = 0;
      for (Text value : values) { String[] p = value.toString().split(","); count += Long.parseLong(p[0]); cents += Long.parseLong(p[1]); }
      ctx.write(key, new Text(count + "," + cents));
    }
  }
  public static void main(String[] args) throws Exception {
    Configuration conf = new Configuration();
    Job job = Job.getInstance(conf, "events-count-and-amount-cents");
    job.setJarByClass(Events.class); job.setMapperClass(Map.class);
    if (args[0].equals("combiner")) job.setCombinerClass(Sum.class);
    job.setReducerClass(Sum.class); job.setOutputKeyClass(Text.class); job.setOutputValueClass(Text.class);
    FileInputFormat.addInputPath(job, new Path("/events/events.csv"));
    FileOutputFormat.setOutputPath(job, new Path(args[1]));
    System.exit(job.waitForCompletion(true) ? 0 : 1);
  }
}
